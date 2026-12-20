//! NEURON Rust Execution Runtime
//!
//! This is the foundational Rust runtime for the NEURON polyglot execution
//! architecture (M23). It implements a bounded JSON-lines request/response
//! protocol over stdin/stdout.
//!
//! Protocol version: 1
//!
//! Request format (one JSON object per line on stdin):
//! ```json
//! {
//!   "protocol_version": 1,
//!   "request_id": "task-123",
//!   "task_id": "task-123",
//!   "operation": "rust_vector_sum",
//!   "payload": { "values": [1.0, 2.0, 3.0] }
//! }
//! ```
//!
//! Response format (one JSON object per line on stdout):
//! ```json
//! {
//!   "protocol_version": 1,
//!   "request_id": "task-123",
//!   "task_id": "task-123",
//!   "status": "success",
//!   "result": { "sum": 6.0 },
//!   "error": null
//! }
//! ```
//!
//! Supported operations:
//! - `rust_vector_sum`: Sum all values in the input vector
//! - `rust_vector_dot`: Dot product of two vectors
//! - `rust_vector_scale`: Scale a vector by a scalar factor
//!
//! Health check: `--health` flag prints version info and exits.
//!
//! SECURITY NOTES:
//! - This runtime executes deterministic numerical operations only.
//! - No arbitrary code execution, no shell interpolation, no file access.
//! - Input values are validated before computation.
//! - Large models/media are NEVER transferred through this protocol;
//!   use the existing NEURON asset storage instead.
//! - Input size is bounded to prevent resource exhaustion.

use serde::{Deserialize, Serialize};
use std::io::{self, BufRead, Read, Write};
use std::process;

const PROTOCOL_VERSION: u32 = 1;
const RUNTIME_VERSION: &str = "0.1.0";
const RUNTIME_ID: &str = "rust";
const MAX_INPUT_VALUES: usize = 1_000_000; // 1M values max per request
const MAX_REQUEST_BYTES: usize = 10 * 1024 * 1024; // 10 MB max request line
const MAX_RESPONSE_BYTES: usize = 10 * 1024 * 1024; // 10 MB max response line

/// A request from the NEURON worker.
#[derive(Debug, Deserialize)]
struct RuntimeRequest {
    #[serde(rename = "protocol_version")]
    version: u32,
    #[serde(rename = "request_id")]
    request_id: String,
    #[serde(rename = "task_id")]
    task_id: String,
    operation: String,
    payload: serde_json::Value,
}

/// A response to the NEURON worker.
#[derive(Debug, Serialize)]
struct RuntimeResponse {
    #[serde(rename = "protocol_version")]
    version: u32,
    #[serde(rename = "request_id")]
    request_id: String,
    #[serde(rename = "task_id")]
    task_id: String,
    status: String,
    #[serde(skip_serializing_if = "Option::is_none")]
    result: Option<serde_json::Value>,
    #[serde(skip_serializing_if = "Option::is_none")]
    error: Option<String>,
}

impl RuntimeResponse {
    fn success(request_id: &str, task_id: &str, result: serde_json::Value) -> Self {
        RuntimeResponse {
            version: PROTOCOL_VERSION,
            request_id: request_id.to_string(),
            task_id: task_id.to_string(),
            status: "success".to_string(),
            result: Some(result),
            error: None,
        }
    }

    fn error(request_id: &str, task_id: &str, message: String) -> Self {
        RuntimeResponse {
            version: PROTOCOL_VERSION,
            request_id: request_id.to_string(),
            task_id: task_id.to_string(),
            status: "error".to_string(),
            result: None,
            error: Some(message),
        }
    }

    fn to_json(&self) -> String {
        serde_json::to_string(self).unwrap_or_else(|e| {
            format!(
                r#"{{"protocol_version":1,"request_id":"{}","task_id":"{}","status":"error","result":null,"error":"failed to serialize response: {}"}}"#,
                self.request_id, self.task_id, e
            )
        })
    }
}

/// Execute rust_vector_sum: sum all values in the input vector.
fn execute_vector_sum(req: &RuntimeRequest) -> RuntimeResponse {
    let values = match req.payload.get("values") {
        Some(v) => v,
        None => {
            return RuntimeResponse::error(
                &req.request_id,
                &req.task_id,
                "missing 'values' in payload".to_string(),
            );
        }
    };

    let arr = match values.as_array() {
        Some(a) => a,
        None => {
            return RuntimeResponse::error(
                &req.request_id,
                &req.task_id,
                "'values' must be an array".to_string(),
            );
        }
    };

    if arr.len() > MAX_INPUT_VALUES {
        return RuntimeResponse::error(
            &req.request_id,
            &req.task_id,
            format!(
                "input too large: {} values (max {})",
                arr.len(),
                MAX_INPUT_VALUES
            ),
        );
    }

    let mut sum = 0.0f64;
    for v in arr {
        let num = match v.as_f64() {
            Some(n) if n.is_finite() => n,
            _ => {
                return RuntimeResponse::error(
                    &req.request_id,
                    &req.task_id,
                    "all values in 'values' must be finite numbers".to_string(),
                );
            }
        };
        sum += num;
    }

    RuntimeResponse::success(
        &req.request_id,
        &req.task_id,
        serde_json::json!({
            "sum": sum,
            "count": arr.len(),
        }),
    )
}

/// Execute rust_vector_dot: dot product of two vectors.
fn execute_vector_dot(req: &RuntimeRequest) -> RuntimeResponse {
    let a = match req.payload.get("a").and_then(|v| v.as_array()) {
        Some(a) => a,
        None => {
            return RuntimeResponse::error(
                &req.request_id,
                &req.task_id,
                "missing or invalid 'a' array in payload".to_string(),
            );
        }
    };

    let b = match req.payload.get("b").and_then(|v| v.as_array()) {
        Some(b) => b,
        None => {
            return RuntimeResponse::error(
                &req.request_id,
                &req.task_id,
                "missing or invalid 'b' array in payload".to_string(),
            );
        }
    };

    if a.len() != b.len() {
        return RuntimeResponse::error(
            &req.request_id,
            &req.task_id,
            format!(
                "vector length mismatch: a has {} elements, b has {} elements",
                a.len(),
                b.len()
            ),
        );
    }

    if a.len() > MAX_INPUT_VALUES {
        return RuntimeResponse::error(
            &req.request_id,
            &req.task_id,
            format!(
                "input too large: {} values (max {})",
                a.len(),
                MAX_INPUT_VALUES
            ),
        );
    }

    let mut dot = 0.0f64;
    for (va, vb) in a.iter().zip(b.iter()) {
        let na = match va.as_f64() {
            Some(n) if n.is_finite() => n,
            _ => {
                return RuntimeResponse::error(
                    &req.request_id,
                    &req.task_id,
                    "all values in 'a' must be finite numbers".to_string(),
                );
            }
        };
        let nb = match vb.as_f64() {
            Some(n) if n.is_finite() => n,
            _ => {
                return RuntimeResponse::error(
                    &req.request_id,
                    &req.task_id,
                    "all values in 'b' must be finite numbers".to_string(),
                );
            }
        };
        dot += na * nb;
    }

    RuntimeResponse::success(
        &req.request_id,
        &req.task_id,
        serde_json::json!({
            "dot": dot,
            "length": a.len(),
        }),
    )
}

/// Execute rust_vector_scale: scale a vector by a scalar factor.
fn execute_vector_scale(req: &RuntimeRequest) -> RuntimeResponse {
    let values = match req.payload.get("values").and_then(|v| v.as_array()) {
        Some(a) => a,
        None => {
            return RuntimeResponse::error(
                &req.request_id,
                &req.task_id,
                "missing or invalid 'values' array in payload".to_string(),
            );
        }
    };

    let factor = match req.payload.get("factor").and_then(|v| v.as_f64()) {
        Some(f) if f.is_finite() => f,
        _ => {
            return RuntimeResponse::error(
                &req.request_id,
                &req.task_id,
                "missing or invalid 'factor' in payload".to_string(),
            );
        }
    };

    if values.len() > MAX_INPUT_VALUES {
        return RuntimeResponse::error(
            &req.request_id,
            &req.task_id,
            format!(
                "input too large: {} values (max {})",
                values.len(),
                MAX_INPUT_VALUES
            ),
        );
    }

    // Validate all inputs are finite numbers before computing
    for v in values.iter() {
        match v.as_f64() {
            Some(n) if n.is_finite() => {}
            _ => {
                return RuntimeResponse::error(
                    &req.request_id,
                    &req.task_id,
                    "all values must be finite numbers".to_string(),
                );
            }
        }
    }

    let scaled: Vec<serde_json::Value> = values
        .iter()
        .map(|v| {
            serde_json::Value::Number(
                serde_json::Number::from_f64(v.as_f64().unwrap() * factor).unwrap(),
            )
        })
        .collect();

    RuntimeResponse::success(
        &req.request_id,
        &req.task_id,
        serde_json::json!({
            "values": scaled,
            "factor": factor,
        }),
    )
}

/// Execute a single request and produce a response.
fn execute_request(req: &RuntimeRequest) -> RuntimeResponse {
    // Validate protocol version
    if req.version != PROTOCOL_VERSION {
        return RuntimeResponse::error(
            &req.request_id,
            &req.task_id,
            format!(
                "unsupported protocol version: {} (expected {})",
                req.version, PROTOCOL_VERSION
            ),
        );
    }

    match req.operation.as_str() {
        "rust_vector_sum" => execute_vector_sum(req),
        "rust_vector_dot" => execute_vector_dot(req),
        "rust_vector_scale" => execute_vector_scale(req),
        _ => RuntimeResponse::error(
            &req.request_id,
            &req.task_id,
            format!("unsupported operation: {}", req.operation),
        ),
    }
}

/// Main entry point for the Rust runtime worker.
///
/// Reads JSON-lines requests from stdin, executes them, and writes JSON-lines
/// responses to stdout. Diagnostic messages go to stderr.
fn main() {
    let args: Vec<String> = std::env::args().collect();

    // Health check mode
    if args.len() > 1 && args[1] == "--health" {
        println!(
            "{}",
            serde_json::to_string(&serde_json::json!({
                "runtime": RUNTIME_ID,
                "version": RUNTIME_VERSION,
                "protocol": PROTOCOL_VERSION,
            }))
            .unwrap()
        );
        process::exit(0);
    }

    // Version mode
    if args.len() > 1 && args[1] == "--version" {
        println!("neuron-rust-runtime {}", RUNTIME_VERSION);
        process::exit(0);
    }

    // Worker mode: read JSON-lines requests from stdin, write responses to stdout
    let stdin = io::stdin();
    let stdout = io::stdout();
    let mut stdout_lock = stdout.lock();

    // Use a bounded reader that enforces MAX_REQUEST_BYTES while reading,
    // so hostile input does not accumulate in memory before being rejected.
    let mut bounded_stdin = stdin.lock().take(MAX_REQUEST_BYTES as u64 + 1);

    for line in bounded_stdin.by_ref().lines() {
        let line = match line {
            Ok(l) => l,
            Err(e) => {
                eprintln!("ERROR: failed to read stdin: {}", e);
                process::exit(1);
            }
        };

        let line = line.trim().to_string();
        if line.is_empty() {
            continue;
        }

        // Check if we hit the take() limit (input too large)
        // take() stops reading after the limit, so if the line is exactly
        // at the boundary it could be truncated. We check length explicitly.
        if line.len() > MAX_REQUEST_BYTES {
            let resp = RuntimeResponse::error(
                "",
                "",
                format!(
                    "request too large: {} bytes (max {})",
                    line.len(),
                    MAX_REQUEST_BYTES
                ),
            );
            let _ = writeln!(stdout_lock, "{}", resp.to_json());
            let _ = stdout_lock.flush();
            continue;
        }

        // Parse request
        let req: RuntimeRequest = match serde_json::from_str(&line) {
            Ok(v) => v,
            Err(e) => {
                let resp = RuntimeResponse::error("", "", format!("invalid JSON: {}", e));
                let _ = writeln!(stdout_lock, "{}", resp.to_json());
                let _ = stdout_lock.flush();
                continue;
            }
        };

        let resp = execute_request(&req);

        // Enforce response size limit before writing.
        // Serialize first, then check size to avoid partial output.
        let resp_json = match serde_json::to_string(&resp) {
            Ok(s) => s,
            Err(e) => {
                eprintln!("ERROR: failed to serialize response: {}", e);
                process::exit(1);
            }
        };

        if resp_json.len() > MAX_RESPONSE_BYTES {
            // Return a structured size-limit failure instead of truncating.
            let size_err = RuntimeResponse::error(
                &resp.request_id,
                &resp.task_id,
                format!(
                    "response too large: {} bytes (max {})",
                    resp_json.len(),
                    MAX_RESPONSE_BYTES
                ),
            );
            let size_err_json = serde_json::to_string(&size_err).unwrap_or_else(|_| {
                r#"{"protocol_version":1,"request_id":"","task_id":"","status":"error","result":null,"error":"response too large"}"#.to_string()
            });
            let _ = writeln!(stdout_lock, "{}", size_err_json);
            let _ = stdout_lock.flush();
            continue;
        }

        let _ = writeln!(stdout_lock, "{}", resp_json);
        let _ = stdout_lock.flush();
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_vector_sum() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-1".to_string(),
            task_id: "task-1".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": [1.0, 2.0, 3.0]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp
            .result
            .as_ref()
            .and_then(|v| v.get("sum"))
            .and_then(|v| v.as_f64())
            .unwrap();
        assert!((sum - 6.0).abs() < 1e-9);
    }

    #[test]
    fn test_vector_dot() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-2".to_string(),
            task_id: "task-2".to_string(),
            operation: "rust_vector_dot".to_string(),
            payload: serde_json::json!({"a": [1.0, 2.0], "b": [3.0, 4.0]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let dot = resp
            .result
            .as_ref()
            .and_then(|v| v.get("dot"))
            .and_then(|v| v.as_f64())
            .unwrap();
        assert!((dot - 11.0).abs() < 1e-9);
    }

    #[test]
    fn test_vector_scale() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-3".to_string(),
            task_id: "task-3".to_string(),
            operation: "rust_vector_scale".to_string(),
            payload: serde_json::json!({"values": [1.0, 2.0], "factor": 3.0}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let values = resp
            .result
            .as_ref()
            .and_then(|v| v.get("values"))
            .and_then(|v| v.as_array())
            .unwrap();
        assert_eq!(values.len(), 2);
        assert!((values[0].as_f64().unwrap() - 3.0).abs() < 1e-9);
        assert!((values[1].as_f64().unwrap() - 6.0).abs() < 1e-9);
    }

    #[test]
    fn test_invalid_version() {
        let req = RuntimeRequest {
            version: 999,
            request_id: "test-4".to_string(),
            task_id: "task-4".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::Value::Null,
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("unsupported protocol version"));
    }

    #[test]
    fn test_unsupported_operation() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-5".to_string(),
            task_id: "task-5".to_string(),
            operation: "unknown_op".to_string(),
            payload: serde_json::Value::Null,
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("unsupported operation"));
    }

    #[test]
    fn test_empty_values() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-6".to_string(),
            task_id: "task-6".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": []}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp
            .result
            .as_ref()
            .and_then(|v| v.get("sum"))
            .and_then(|v| v.as_f64())
            .unwrap();
        assert!((sum - 0.0).abs() < 1e-9);
    }

    #[test]
    fn test_non_finite_rejected() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-7".to_string(),
            task_id: "task-7".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": [1.0, "abc"]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
    }

    #[test]
    fn test_dot_length_mismatch() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-8".to_string(),
            task_id: "task-8".to_string(),
            operation: "rust_vector_dot".to_string(),
            payload: serde_json::json!({"a": [1.0, 2.0], "b": [3.0]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("length mismatch"));
    }

    #[test]
    fn test_input_too_large() {
        let too_many: Vec<f64> = vec![1.0; MAX_INPUT_VALUES + 1];
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-9".to_string(),
            task_id: "task-9".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": too_many}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("input too large"));
    }

    #[test]
    fn test_missing_values_field() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-10".to_string(),
            task_id: "task-10".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("missing 'values'"));
    }

    #[test]
    fn test_missing_operation() {
        // An empty operation string should be rejected as unsupported
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-11".to_string(),
            task_id: "task-11".to_string(),
            operation: "".to_string(),
            payload: serde_json::json!({}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("unsupported operation"));
    }

    #[test]
    fn test_empty_request_id_and_task_id() {
        // Error responses for malformed requests may have empty IDs
        let req = RuntimeRequest {
            version: 1,
            request_id: "".to_string(),
            task_id: "".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": [1.0]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        assert_eq!(resp.request_id, "");
        assert_eq!(resp.task_id, "");
    }

    #[test]
    fn test_negative_numbers() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-12".to_string(),
            task_id: "task-12".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": [-1.0, -2.0, -3.0]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp
            .result
            .as_ref()
            .and_then(|v| v.get("sum"))
            .and_then(|v| v.as_f64())
            .unwrap();
        assert!((sum - (-6.0)).abs() < 1e-9);
    }

    #[test]
    fn test_large_valid_numbers() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-13".to_string(),
            task_id: "task-13".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": [1e15, 2e15]}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp
            .result
            .as_ref()
            .and_then(|v| v.get("sum"))
            .and_then(|v| v.as_f64())
            .unwrap();
        assert!((sum - 3e15).abs() < 1e-6);
    }

    #[test]
    fn test_boundary_max_values() {
        // Exactly MAX_INPUT_VALUES values should be accepted
        let values: Vec<f64> = vec![1.0; MAX_INPUT_VALUES];
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-14".to_string(),
            task_id: "task-14".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_json::json!({"values": values}),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp
            .result
            .as_ref()
            .and_then(|v| v.get("sum"))
            .and_then(|v| v.as_f64())
            .unwrap();
        assert!((sum - (MAX_INPUT_VALUES as f64)).abs() < 1e-3);
    }
}
