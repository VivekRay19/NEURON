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
    "input_indices": [0, 1, 2],  # optional: indices of inputs this task processes
    "requirements_file": "path/to/requirements.txt",  # optional
    "virtual_env": false  # optional
}

Output JSON schema (written to stdout):
{
    "predictions": [...],
    "inference_time_ms": 123,
    "input_indices": [0, 1, 2],
    "error": null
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


def setup_virtual_env(requirements_file: str, virtual_env: bool) -> tuple[bool, str]:
    """Set up virtual environment and install requirements if specified.
    Returns (success, python_executable_path)"""
    if not virtual_env or not requirements_file:
        return True, sys.executable

    try:
        import subprocess
        venv_dir = os.path.join(os.path.dirname(requirements_file), ".venv")
        if not os.path.exists(venv_dir):
            subprocess.run([sys.executable, "-m", "venv", venv_dir], check=True, capture_output=True)

        # Determine pip and python paths
        if sys.platform == "win32":
            pip_path = os.path.join(venv_dir, "Scripts", "pip")
            python_path = os.path.join(venv_dir, "Scripts", "python")
        else:
            pip_path = os.path.join(venv_dir, "bin", "pip")
            python_path = os.path.join(venv_dir, "bin", "python")

        # Install requirements
        subprocess.run([pip_path, "install", "-r", requirements_file], check=True, capture_output=True)
        # Return the venv python path for the caller to use
        return True, python_path
    except Exception as e:
        print(f"WARNING: Failed to set up virtual environment: {e}", file=sys.stderr)
        return False, sys.executable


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
    input_indices = config.get("input_indices", list(range(len(config.get("input_paths", [])))))
    requirements_file = config.get("requirements_file")
    virtual_env = config.get("virtual_env", False)

    # Track actual execution device/provider
    actual_device = "cpu"
    actual_provider = ""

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

    # Set up virtual environment if requested
    python_executable = sys.executable
    if requirements_file:
        success, python_executable = setup_virtual_env(requirements_file, virtual_env)
        if not success:
            print("WARNING: Failed to set up virtual environment, continuing with system Python", file=sys.stderr)

    # Measure total inference time
    total_start_time = time.time()

    try:
        # Detect framework if auto
        if framework == "auto":
            model_ext = os.path.splitext(model_path)[1].lower()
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
            # Get actual execution provider
            providers = session.get_providers()
            actual_provider = providers[0] if providers else "CPUExecutionProvider"
            if "CUDA" in actual_provider:
                actual_device = "cuda"
            elif "CoreML" in actual_provider:
                actual_device = "mps"
            else:
                actual_device = "cpu"
            # Load all input data
            all_input_data = [load_input_data(p) for p in config["input_paths"]]
            # Run inference for each input
            all_predictions = []
            for input_data in all_input_data:
                predictions = run_inference_onnx(session, input_name, input_data)
                all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)

        elif framework == "pytorch":
            model, device_obj = load_model_pytorch(config["model_path"], device)
            actual_device = str(device_obj)
            all_input_data = [load_input_data(p) for p in config["input_paths"]]
            all_predictions = []
            for input_data in all_input_data:
                predictions = run_inference_pytorch(model, device, input_data)
                all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)

        elif framework == "tensorflow":
            model = load_model_tensorflow(config["model_path"])
            # Check if TensorFlow is using GPU
            import tensorflow as tf
            gpus = tf.config.list_physical_devices('GPU')
            if gpus:
                actual_device = "cuda"
            else:
                actual_device = "cpu"
            all_input_data = [load_input_data(p) for p in config["input_paths"]]
            all_predictions = []
            for input_data in all_input_data:
                predictions = run_inference_tensorflow(model, input_data)
                all_predictions.append(predictions.tolist() if hasattr(predictions, "tolist") else predictions)

        else:
            # Try custom module
            spec = importlib.util.spec_from_file_location("model", config["model_path"])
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
            "inference_time_ms": int((time.time() - total_start_time) * 1000),
            "input_indices": config.get("input_indices", list(range(len(config.get("input_paths", []))))),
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
            "error": f"{type(e).__name__}: {str(e)}"
        }
        print(json.dumps(error_result), file=sys.stdout)
        print(f"ERROR: {traceback.format_exc()}", file=sys.stderr)
        sys.exit(1)


if __name__ == "__main__":
    main()