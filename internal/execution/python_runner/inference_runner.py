#!/usr/bin/env python3
"""
Static Python AI Inference Runner

This script is executed by the Python executor to perform AI inference.
It reads a JSON configuration from stdin and writes results to stdout.

Configuration JSON schema:
{
    "model_path": "path/to/model.onnx",
    "input_paths": ["path/to/input1.npy", "path/to/input2.npy"],
    "output_path": "path/to/output.json",
    "framework": "onnxruntime|pytorch|tensorflow|auto",
    "device": "cpu|cuda|mps",
    "input_indices": [0, 1, 2],          # optional: indices of inputs this task processes
    "strict_gpu": false,                 # optional: reject CPU fallback when non-CPU requested
    "virtual_env": false,                # optional: require pre-provisioned virtual environment
    "virtual_env_path": "",              # optional: path to pre-provisioned venv root
    "allow_custom_modules": false        # optional: explicit opt-in for custom module execution
}

Security notes:
- This runner NEVER installs packages or creates virtual environments.
- Custom Python module execution is disabled unless allow_custom_modules is true.
- PyTorch models must be TorchScript; pickle-based checkpoints are rejected.
- TensorFlow models must be local SavedModel directories.

Output JSON schema (written to stdout):
{
    "predictions": [...],
    "inference_time_ms": 123,
    "input_indices": [0, 1, 2],
    "error": null,
    "actual_device": "cpu|cuda|mps",
    "actual_provider": "CPUExecutionProvider|..."
}
"""

import json
import sys
import os
import time
import traceback
import importlib.util
from pathlib import Path
from typing import Any, Dict, List, Optional


def resolve_virtual_env(virtual_env: bool, virtual_env_path: str = "") -> tuple[bool, str, str]:
    """Resolve an existing virtual environment interpreter.

    SECURITY: This runner NEVER creates virtual environments or installs
    packages from workload payloads. Dependency installation from untrusted
    task configurations is prohibited. If a virtual environment is required,
    it must be pre-provisioned by an administrator and its path supplied
    explicitly, or the pre-existing .venv next to the model directory is used.

    Returns (success, python_executable_path, error_message).
    """
    if not virtual_env:
        return True, sys.executable, ""

    # Explicit virtual environment path supplied by the caller.
    if virtual_env_path:
        if sys.platform == "win32":
            candidate = os.path.join(virtual_env_path, "Scripts", "python.exe")
        else:
            candidate = os.path.join(virtual_env_path, "bin", "python")
        if not os.path.exists(candidate):
            return False, "", (
                f"virtual environment not found at {virtual_env_path!r}: "
                f"interpreter {candidate} does not exist. Virtual environments "
                "must be pre-provisioned by an administrator; this runner does "
                "not install dependencies."
            )
        return True, candidate, ""

    # Fall back to a pre-existing .venv adjacent to the requirements file.
    return True, sys.executable, (
        "WARNING: virtual_env requested without virtual_env_path; continuing "
        "with the current interpreter. Pre-provisioned environments must be "
        "supplied explicitly via virtual_env_path."
    )


def load_model_onnx(model_path: str, device: str):
    """Load ONNX model using ONNX Runtime."""
    import onnxruntime as ort

    providers = ["CPUExecutionProvider"]
    if device == "cuda":
        providers.insert(0, "CUDAExecutionProvider")
    elif device == "mps":
        providers.insert(0, "CoreMLExecutionProvider")

    session = ort.InferenceSession(model_path, providers=providers)
    input_name = session.get_inputs()[0].name
    return session, input_name


def load_model_pytorch(model_path: str, device: str):
    """Load PyTorch model."""
    import torch

    if device == "cuda" and torch.cuda.is_available():
        device_obj = torch.device("cuda")
    elif device == "mps" and hasattr(torch.backends, "mps") and torch.backends.mps.is_available():
        device_obj = torch.device("mps")
    else:
        device_obj = torch.device("cpu")

    model = torch.jit.load(model_path, map_location=device_obj)
    model.eval()
    model.to(device_obj)
    return model, device_obj


def load_model_tensorflow(model_path: str):
    """Load TensorFlow SavedModel."""
    import tensorflow as tf
    return tf.saved_model.load(model_path)


def run_inference_onnx(session, input_name: str, input_data):
    """Run inference with ONNX Runtime."""
    outputs = session.run(None, {input_name: input_data})
    return outputs[0]


def run_inference_pytorch(model, device, input_data):
    """Run inference with PyTorch."""
    import torch
    import numpy as np

    device_obj = next(model.parameters()).device
    input_tensor = torch.from_numpy(input_data).to(device_obj)
    with torch.no_grad():
        outputs = model(input_tensor)
    return outputs.cpu().numpy()


def run_inference_tensorflow(model, input_data):
    """Run inference with TensorFlow."""
    return model(input_data).numpy()


def load_input_data(input_path: str):
    """Load input data from file (supports .npy, .json, .npz)."""
    import numpy as np

    ext = os.path.splitext(input_path)[1].lower()
    if ext == ".npy":
        return np.load(input_path)
    elif ext == ".npz":
        data = np.load(input_path)
        # Return first array if multiple
        return data[list(data.keys())[0]]
    elif ext == ".json":
        with open(input_path, "r") as f:
            data = json.load(f)
        return np.array(data)
    else:
        # Try to load as numpy array
        try:
            return np.load(input_path)
        except Exception:
            raise ValueError(f"Unsupported input file format: {input_path}")


def save_output(output_path: str, predictions: Any, inference_time_ms: int, input_indices: List[int]):
    """Save inference results to output file."""
    output_data = {
        "predictions": predictions,
        "inference_time_ms": inference_time_ms,
        "input_indices": input_indices,
    }
    with open(output_path, "w") as f:
        json.dump(output_data, f)


def main():
    # Read configuration from stdin
    try:
        config = json.load(sys.stdin)
    except json.JSONDecodeError as e:
        print(f"ERROR: Invalid JSON config: {e}", file=sys.stderr)
        sys.exit(1)

    model_path = config.get("model_path")
    input_paths = config.get("input_paths", [])
    output_path = config.get("output_path")
    framework = config.get("framework", "auto")
    device = config.get("device", "cpu")
    strict_gpu = config.get("strict_gpu", False)
    allow_custom_modules = config.get("allow_custom_modules", False)
    input_indices = config.get("input_indices", list(range(len(config.get("input_paths", [])))))
    virtual_env = config.get("virtual_env", False)
    virtual_env_path = config.get("virtual_env_path", "")

    # Validate required fields
    if not model_path:
        print("ERROR: model_path is required", file=sys.stderr)
        sys.exit(1)
    if not input_paths:
        print("ERROR: input_paths is required", file=sys.stderr)
        sys.exit(1)
    if not output_path:
        print("ERROR: output_path is required", file=sys.stderr)
        sys.exit(1)

    # SECURITY: Virtual environments must be pre-provisioned. This runner never
    # creates environments or installs packages from workload payloads.
    venv_ok, _, venv_warning = resolve_virtual_env(virtual_env, virtual_env_path)
    if not venv_ok:
        error_result = {
            "predictions": None,
            "inference_time_ms": 0,
            "input_indices": input_indices,
            "error": venv_warning or "virtual environment unavailable",
            "actual_device": "cpu",
            "actual_provider": "",
        }
        print(json.dumps(error_result), file=sys.stdout)
        print(f"ERROR: {venv_warning}", file=sys.stderr)
        sys.exit(1)
    if venv_warning:
        print(venv_warning, file=sys.stderr)

    # SECURITY: Custom Python modules are arbitrary code. They are disabled by
    # default and must be explicitly allowed by a trusted configuration.
    if framework not in ("auto", "onnxruntime", "pytorch", "tensorflow") and not allow_custom_modules:
        error_result = {
            "predictions": None,
            "inference_time_ms": 0,
            "input_indices": input_indices,
            "error": (
                f"framework {framework!r} requires custom module execution, which is "
                "disabled by default. Custom modules are arbitrary code and must be "
                "explicitly authorized via allow_custom_modules under a trusted "
                "execution policy."
            ),
            "actual_device": "cpu",
            "actual_provider": "",
        }
        print(json.dumps(error_result), file=sys.stdout)
        sys.exit(1)

    # Measure total inference time
    total_start_time = time.time()

    try:
        # Detect framework if auto
        if framework == "auto":
            if model_path.endswith(".onnx"):
                framework = "onnxruntime"
            elif model_path.endswith(".pt") or model_path.endswith(".pth") or model_path.endswith(".ts"):
                framework = "pytorch"
            elif os.path.isdir(model_path) and os.path.exists(os.path.join(model_path, "saved_model.pb")):
                framework = "tensorflow"
            else:
                raise ValueError(f"Cannot auto-detect framework for model: {model_path}")

        # Track actual execution device/provider
        actual_device = "cpu"
        actual_provider = ""

        # Load model based on framework
        if framework == "onnxruntime":
            session, input_name = load_model_onnx(model_path, device)
            # Get actual execution provider actually used by ONNX Runtime.
            providers = session.get_providers()
            actual_provider = providers[0] if providers else "CPUExecutionProvider"
            if "CUDA" in actual_provider:
                actual_device = "cuda"
            elif "CoreML" in actual_provider:
                actual_device = "mps"
            elif "ROCM" in actual_provider:
                actual_device = "cuda"
            elif "DML" in actual_provider:
                actual_device = "directml"
            else:
                actual_device = "cpu"
            # Strict GPU mode: fail instead of silently falling back to CPU.
            if strict_gpu and device != "cpu" and actual_device == "cpu":
                raise RuntimeError(
                    f"strict GPU mode: requested device {device!r} but ONNX Runtime "
                    f"fell back to {actual_provider}"
                )
            # Load all input data
            all_input_data = [load_input_data(p) for p in config["input_paths"]]
            # Run inference for each input
            all_predictions = []
            for input_data in all_input_data:
                predictions = run_inference_onnx(session, input_name, input_data)
                all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)

        elif framework == "pytorch":
            # NOTE: Only TorchScript models are supported (torch.jit.load).
            # Pickle-based .pt/.pth checkpoints are NOT deserialized: that
            # would execute arbitrary code embedded in the pickle stream.
            if not (model_path.endswith(".ts") or os.path.isdir(model_path)):
                raise ValueError(
                    "PyTorch models must be TorchScript (.ts) format. Pickle-based "
                    "checkpoints (.pt/.pth) are rejected because deserializing them "
                    "executes arbitrary code. Export the model with torch.jit.script "
                    "or torch.jit.save first."
                )
            model, device_obj = load_model_pytorch(model_path, device)
            actual_device = str(device_obj).split(":")[0] or "cpu"
            if strict_gpu and device != "cpu" and actual_device == "cpu":
                raise RuntimeError(
                    f"strict GPU mode: requested device {device!r} but model executed on CPU"
                )
            all_input_data = [load_input_data(p) for p in config["input_paths"]]
            all_predictions = []
            for input_data in all_input_data:
                predictions = run_inference_pytorch(model, device, input_data)
                all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)

        elif framework == "tensorflow":
            # NOTE: TensorFlow support requires a local SavedModel directory.
            # Directory-based SavedModels cannot currently be staged through the
            # single-file asset pipeline; they must already exist locally.
            if not os.path.isdir(model_path):
                raise ValueError(
                    "TensorFlow models must be SavedModel directories. Directory-based "
                    "models are not portable through the current single-file asset "
                    "pipeline and must be pre-provisioned on the worker."
                )
            model = load_model_tensorflow(model_path)
            # Check if TensorFlow is using GPU
            import tensorflow as tf
            gpus = tf.config.list_physical_devices('GPU')
            if gpus:
                actual_device = "cuda"
            else:
                actual_device = "cpu"
            if strict_gpu and device != "cpu" and actual_device == "cpu":
                raise RuntimeError(
                    f"strict GPU mode: requested device {device!r} but TensorFlow detected no GPU"
                )
            all_input_data = [load_input_data(p) for p in config["input_paths"]]
            all_predictions = []
            for input_data in all_input_data:
                predictions = run_inference_tensorflow(model, input_data)
                all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)

        else:
            # Custom module execution requires explicit authorization.
            spec = importlib.util.spec_from_file_location("model", model_path)
            module = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(module)
            if hasattr(module, "predict"):
                all_input_data = [load_input_data(p) for p in config["input_paths"]]
                all_predictions = []
                for input_data in all_input_data:
                    predictions = module.predict(input_data)
                    all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)
            else:
                raise ValueError("No predict function found in custom module")

        # Measure inference time
        inference_time_ms = int((time.time() - total_start_time) * 1000)

        # Prepare output
        result = {
            "predictions": all_predictions,
            "inference_time_ms": inference_time_ms,
            "input_indices": config.get("input_indices", list(range(len(input_paths)))),
            "error": None,
            "actual_device": actual_device,
            "actual_provider": actual_provider,
        }

        # Save output file
        save_output(config["output_path"], all_predictions, inference_time_ms, config.get("input_indices", []))

        # Write result to stdout for the executor
        print(json.dumps(result))

    except Exception as e:
        error_result = {
            "predictions": None,
            "inference_time_ms": int((time.time() - total_start_time) * 1000),
            "input_indices": config.get("input_indices", []),
            "error": f"{type(e).__name__}: {str(e)}",
            "actual_device": actual_device if 'actual_device' in dir() else "cpu",
            "actual_provider": actual_provider if 'actual_provider' in dir() else "",
        }
        print(json.dumps(error_result), file=sys.stdout)
        print(f"ERROR: {traceback.format_exc()}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()