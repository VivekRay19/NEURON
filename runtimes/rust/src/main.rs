//! NEXUS Rust Execution Runtime
//!
//! This is the foundational Rust runtime for the NEXUS polyglot execution
//! architecture (M23). It implements a bounded JSON-lines request/response
//! protocol over stdin/stdout.
//!
//! Protocol version: 1
//!
//! Request format (one JSON object per line on stdin):
//! ```json
//! {
//!   "version": 1,
//!   "request_id": "task-123",
//!   "operation": "rust_vector_sum",
//!   "payload": { "values": [1.0, 2.0, 3.0] }
//! }
//! ```
//!
//! Response format (one JSON object per line on stdout):
//! ```json
//! {
//!   "version": 1,
//!   "request_id": "task-123",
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
//!   use the existing NEXUS asset storage instead.

use std::io::{self, BufRead, Write};
use std::process;

const PROTOCOL_VERSION: u32 = 1;
const RUNTIME_VERSION: &str = "0.1.0";
const RUNTIME_ID: &str = "rust";
const MAX_INPUT_VALUES: usize = 1_000_000; // 1M values max per request

/// A request from the NEXUS worker.
#[derive(Debug)]
struct RuntimeRequest {
    version: u32,
    request_id: String,
    operation: String,
    payload: serde_value::Value,
}

/// A response to the NEXUS worker.
#[derive(Debug)]
struct RuntimeResponse {
    version: u32,
    request_id: String,
    status: String,
    result: Option<serde_value::Value>,
    error: Option<String>,
}

/// Minimal JSON value representation (no external dependencies).
mod serde_value {
    use std::fmt;

    #[derive(Debug, Clone, PartialEq)]
    pub enum Value {
        Null,
        Bool(bool),
        Number(f64),
        String(String),
        Array(Vec<Value>),
        Object(Vec<(String, Value)>),
    }

    impl fmt::Display for Value {
        fn fmt(&self, f: &mut fmt::Formatter) -> fmt::Result {
            match self {
                Value::Null => write!(f, "null"),
                Value::Bool(b) => write!(f, "{}", b),
                Value::Number(n) => write!(f, "{}", n),
                Value::String(s) => write!(f, "\"{}\"", s),
                Value::Array(arr) => {
                    write!(f, "[")?;
                    for (i, v) in arr.iter().enumerate() {
                        if i > 0 {
                            write!(f, ",")?;
                        }
                        write!(f, "{}", v)?;
                    }
                    write!(f, "]")
                }
                Value::Object(obj) => {
                    write!(f, "{{")?;
                    for (i, (k, v)) in obj.iter().enumerate() {
                        if i > 0 {
                            write!(f, ",")?;
                        }
                        write!(f, "\"{}\":{}", k, v)?;
                    }
                    write!(f, "}}")
                }
            }
        }
    }

    /// Parse a JSON string into a Value.
    pub fn parse(input: &str) -> Result<Value, String> {
        let mut parser = Parser::new(input);
        parser.skip_whitespace();
        let value = parser.parse_value()?;
        parser.skip_whitespace();
        if parser.pos < parser.input.len() {
            return Err(format!("unexpected trailing characters at position {}", parser.pos));
        }
        Ok(value)
    }

    struct Parser<'a> {
        input: &'a [u8],
        pos: usize,
    }

    impl<'a> Parser<'a> {
        fn new(input: &'a str) -> Self {
            Parser {
                input: input.as_bytes(),
                pos: 0,
            }
        }

        fn skip_whitespace(&mut self) {
            while self.pos < self.input.len() && (self.input[self.pos] as char).is_whitespace() {
                self.pos += 1;
            }
        }

        fn peek(&self) -> Option<u8> {
            if self.pos < self.input.len() {
                Some(self.input[self.pos])
            } else {
                None
            }
        }

        fn next_byte(&mut self) -> Result<u8, String> {
            if self.pos < self.input.len() {
                let b = self.input[self.pos];
                self.pos += 1;
                Ok(b)
            } else {
                Err("unexpected end of input".to_string())
            }
        }

        fn expect(&mut self, expected: u8) -> Result<(), String> {
            let b = self.next_byte()?;
            if b != expected {
                return Err(format!(
                    "expected '{}' but got '{}' at position {}",
                    expected as char, b as char, self.pos - 1
                ));
            }
            Ok(())
        }

        fn parse_value(&mut self) -> Result<Value, String> {
            self.skip_whitespace();
            match self.peek() {
                Some(b'n') => {
                    self.expect_string("null")?;
                    Ok(Value::Null)
                }
                Some(b't') => {
                    self.expect_string("true")?;
                    Ok(Value::Bool(true))
                }
                Some(b'f') => {
                    self.expect_string("false")?;
                    Ok(Value::Bool(false))
                }
                Some(b'"') => {
                    self.pos += 1;
                    let mut s = String::new();
                    loop {
                        match self.next_byte()? {
                            b'"' => break,
                            b'\\' => {
                                let esc = self.next_byte()?;
                                match esc {
                                    b'"' => s.push('"'),
                                    b'\\' => s.push('\\'),
                                    b'n' => s.push('\n'),
                                    b't' => s.push('\t'),
                                    b'r' => s.push('\r'),
                                    _ => return Err(format!("invalid escape: \\{}", esc as char)),
                                }
                            }
                            b => s.push(b as char),
                        }
                    }
                    Ok(Value::String(s))
                }
                Some(b'[') => {
                    self.pos += 1;
                    let mut arr = Vec::new();
                    self.skip_whitespace();
                    if self.peek() == Some(b']') {
                        self.pos += 1;
                        return Ok(Value::Array(arr));
                    }
                    loop {
                        let v = self.parse_value()?;
                        arr.push(v);
                        self.skip_whitespace();
                        match self.peek() {
                            Some(b',') => {
                                self.pos += 1;
                            }
                            Some(b']') => {
                                self.pos += 1;
                                break;
                            }
                            _ => return Err("expected ',' or ']' in array".to_string()),
                        }
                    }
                    Ok(Value::Array(arr))
                }
                Some(b'{') => {
                    self.pos += 1;
                    let mut obj = Vec::new();
                    self.skip_whitespace();
                    if self.peek() == Some(b'}') {
                        self.pos += 1;
                        return Ok(Value::Object(obj));
                    }
                    loop {
                        self.skip_whitespace();
                        if self.peek() != Some(b'"') {
                            return Err("expected string key in object".to_string());
                        }
                        self.pos += 1;
                        let mut key = String::new();
                        loop {
                            match self.next_byte()? {
                                b'"' => break,
                                b'\\' => {
                                    let esc = self.next_byte()?;
                                    match esc {
                                        b'"' => key.push('"'),
                                        b'\\' => key.push('\\'),
                                        b'n' => key.push('\n'),
                                        _ => return Err(format!("invalid escape in key: \\{}", esc as char)),
                                    }
                                }
                                b => key.push(b as char),
                            }
                        }
                        self.skip_whitespace();
                        self.expect(b':')?;
                        let value = self.parse_value()?;
                        obj.push((key, value));
                        self.skip_whitespace();
                        match self.peek() {
                            Some(b',') => {
                                self.pos += 1;
                            }
                            Some(b'}') => {
                                self.pos += 1;
                                break;
                            }
                            _ => return Err("expected ',' or '}' in object".to_string()),
                        }
                    }
                    Ok(Value::Object(obj))
                }
                Some(b'-') | Some(b'0'..=b'9') => {
                    let start = self.pos;
                    if self.peek() == Some(b'-') {
                        self.pos += 1;
                    }
                    while self.pos < self.input.len() && (self.input[self.pos] as char).is_ascii_digit() {
                        self.pos += 1;
                    }
                    if self.pos < self.input.len() && self.input[self.pos] == b'.' {
                        self.pos += 1;
                        while self.pos < self.input.len() && (self.input[self.pos] as char).is_ascii_digit() {
                            self.pos += 1;
                        }
                    }
                    if self.pos < self.input.len() && (self.input[self.pos] == b'e' || self.input[self.pos] == b'E') {
                        self.pos += 1;
                        if self.pos < self.input.len() && (self.input[self.pos] == b'+' || self.input[self.pos] == b'-') {
                            self.pos += 1;
                        }
                        while self.pos < self.input.len() && (self.input[self.pos] as char).is_ascii_digit() {
                            self.pos += 1;
                        }
                    }
                    let num_str = std::str::from_utf8(&self.input[start..self.pos])
                        .map_err(|e| format!("invalid number: {}", e))?;
                    num_str
                        .parse::<f64>()
                        .map(Value::Number)
                        .map_err(|e| format!("invalid number '{}': {}", num_str, e))
                }
                _ => Err(format!("unexpected character at position {}", self.pos)),
            }
        }

        fn expect_string(&mut self, expected: &str) -> Result<(), String> {
            for (i, c) in expected.bytes().enumerate() {
                if self.pos + i >= self.input.len() || self.input[self.pos + i] != c {
                    return Err(format!(
                        "expected '{}' at position {}",
                        expected, self.pos
                    ));
                }
            }
            self.pos += expected.len();
            Ok(())
        }
    }

    impl Value {
        pub fn as_f64(&self) -> Option<f64> {
            match self {
                Value::Number(n) => Some(*n),
                _ => None,
            }
        }

        pub fn as_str(&self) -> Option<&str> {
            match self {
                Value::String(s) => Some(s),
                _ => None,
            }
        }

        pub fn as_array(&self) -> Option<&Vec<Value>> {
            match self {
                Value::Array(arr) => Some(arr),
                _ => None,
            }
        }

        pub fn get(&self, key: &str) -> Option<&Value> {
            match self {
                Value::Object(obj) => obj.iter().find(|(k, _)| k == key).map(|(_, v)| v),
                _ => None,
            }
        }
    }
}

/// Execute a single request and produce a response.
fn execute_request(req: &RuntimeRequest) -> RuntimeResponse {
    // Validate protocol version
    if req.version != PROTOCOL_VERSION {
        return RuntimeResponse {
            version: PROTOCOL_VERSION,
            request_id: req.request_id.clone(),
            status: "error".to_string(),
            result: None,
            error: Some(format!(
                "unsupported protocol version: {} (expected {})",
                req.version, PROTOCOL_VERSION
            )),
        };
    }

    match req.operation.as_str() {
        "rust_vector_sum" => execute_vector_sum(req),
        "rust_vector_dot" => execute_vector_dot(req),
        "rust_vector_scale" => execute_vector_scale(req),
        _ => RuntimeResponse {
            version: PROTOCOL_VERSION,
            request_id: req.request_id.clone(),
            status: "error".to_string(),
            result: None,
            error: Some(format!("unsupported operation: {}", req.operation)),
        },
    }
}

/// Execute rust_vector_sum: sum all values in the input vector.
fn execute_vector_sum(req: &RuntimeRequest) -> RuntimeResponse {
    let values = match req.payload.get("values") {
        Some(v) => v,
        None => {
            return error_response(req, "missing 'values' in payload");
        }
    };

    let arr = match values.as_array() {
        Some(a) => a,
        None => {
            return error_response(req, "'values' must be an array");
        }
    };

    if arr.len() > MAX_INPUT_VALUES {
        return error_response(
            req,
            &format!("input too large: {} values (max {})", arr.len(), MAX_INPUT_VALUES),
        );
    }

    let mut sum = 0.0f64;
    for v in arr {
        match v.as_f64() {
            Some(n) => {
                if !n.is_finite() {
                    return error_response(req, "non-finite value in input");
                }
                sum += n;
            }
            None => {
                return error_response(req, "all values must be numbers");
            }
        }
    }

    success_response(req, serde_value::Value::Object(vec![
        ("sum".to_string(), serde_value::Value::Number(sum)),
        ("count".to_string(), serde_value::Value::Number(arr.len() as f64)),
    ]))
}

/// Execute rust_vector_dot: dot product of two vectors.
fn execute_vector_dot(req: &RuntimeRequest) -> RuntimeResponse {
    let a = match req.payload.get("a").and_then(|v| v.as_array()) {
        Some(a) => a,
        None => {
            return error_response(req, "missing or invalid 'a' array in payload");
        }
    };

    let b = match req.payload.get("b").and_then(|v| v.as_array()) {
        Some(b) => b,
        None => {
            return error_response(req, "missing or invalid 'b' array in payload");
        }
    };

    if a.len() != b.len() {
        return error_response(
            req,
            &format!("vector length mismatch: a has {} elements, b has {} elements", a.len(), b.len()),
        );
    }

    if a.len() > MAX_INPUT_VALUES {
        return error_response(
            req,
            &format!("input too large: {} values (max {})", a.len(), MAX_INPUT_VALUES),
        );
    }

    let mut dot = 0.0f64;
    for (va, vb) in a.iter().zip(b.iter()) {
        let na = match va.as_f64() {
            Some(n) if n.is_finite() => n,
            _ => {
                return error_response(req, "all values in 'a' must be finite numbers");
            }
        };
        let nb = match vb.as_f64() {
            Some(n) if n.is_finite() => n,
            _ => {
                return error_response(req, "all values in 'b' must be finite numbers");
            }
        };
        dot += na * nb;
    }

    success_response(req, serde_value::Value::Object(vec![
        ("dot".to_string(), serde_value::Value::Number(dot)),
        ("length".to_string(), serde_value::Value::Number(a.len() as f64)),
    ]))
}

/// Execute rust_vector_scale: scale a vector by a scalar factor.
fn execute_vector_scale(req: &RuntimeRequest) -> RuntimeResponse {
    let values = match req.payload.get("values").and_then(|v| v.as_array()) {
        Some(a) => a,
        None => {
            return error_response(req, "missing or invalid 'values' array in payload");
        }
    };

    let factor = match req.payload.get("factor").and_then(|v| v.as_f64()) {
        Some(f) if f.is_finite() => f,
        _ => {
            return error_response(req, "missing or invalid 'factor' in payload");
        }
    };

    if values.len() > MAX_INPUT_VALUES {
        return error_response(
            req,
            &format!("input too large: {} values (max {})", values.len(), MAX_INPUT_VALUES),
        );
    }

    let scaled: Vec<serde_value::Value> = values
        .iter()
        .map(|v| match v.as_f64() {
            Some(n) if n.is_finite() => serde_value::Value::Number(n * factor),
            _ => serde_value::Value::Null,
        })
        .collect();

    // Check for non-finite inputs
    for v in values {
        match v.as_f64() {
            Some(n) if n.is_finite() => {}
            _ => {
                return error_response(req, "all values must be finite numbers");
            }
        }
    }

    success_response(req, serde_value::Value::Object(vec![
        ("values".to_string(), serde_value::Value::Array(scaled)),
        ("factor".to_string(), serde_value::Value::Number(factor)),
    ]))
}

fn success_response(req: &RuntimeRequest, result: serde_value::Value) -> RuntimeResponse {
    RuntimeResponse {
        version: PROTOCOL_VERSION,
        request_id: req.request_id.clone(),
        status: "success".to_string(),
        result: Some(result),
        error: None,
    }
}

fn error_response(req: &RuntimeRequest, msg: &str) -> RuntimeResponse {
    RuntimeResponse {
        version: PROTOCOL_VERSION,
        request_id: req.request_id.clone(),
        status: "error".to_string(),
        result: None,
        error: Some(msg.to_string()),
    }
}

fn main() {
    let args: Vec<String> = std::env::args().collect();

    // Health check mode
    if args.len() > 1 && args[1] == "--health" {
        println!("{{\"runtime\":\"{}\",\"version\":\"{}\",\"protocol\":{}}}", RUNTIME_ID, RUNTIME_VERSION, PROTOCOL_VERSION);
        process::exit(0);
    }

    // Version mode
    if args.len() > 1 && args[1] == "--version" {
        println!("nexus-rust-runtime {}", RUNTIME_VERSION);
        process::exit(0);
    }

    // Worker mode: read JSON-lines requests from stdin, write responses to stdout
    let stdin = io::stdin();
    let stdout = io::stdout();
    let mut stdout = stdout.lock();

    for line in stdin.lock().lines() {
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

        // Parse request
        let value = match serde_value::parse(&line) {
            Ok(v) => v,
            Err(e) => {
                let resp = RuntimeResponse {
                    version: PROTOCOL_VERSION,
                    request_id: String::new(),
                    status: "error".to_string(),
                    result: None,
                    error: Some(format!("invalid JSON: {}", e)),
                };
                let _ = writeln!(stdout, "{}", resp_to_json(&resp));
                let _ = stdout.flush();
                continue;
            }
        };

        let version = value.get("version").and_then(|v| v.as_f64()).unwrap_or(0.0) as u32;
        let request_id = value.get("request_id").and_then(|v| v.as_str()).unwrap_or("").to_string();
        let operation = value.get("operation").and_then(|v| v.as_str()).unwrap_or("").to_string();
        let payload = value.get("payload").cloned().unwrap_or(serde_value::Value::Null);

        let req = RuntimeRequest {
            version,
            request_id,
            operation,
            payload,
        };

        let resp = execute_request(&req);
        let _ = writeln!(stdout, "{}", resp_to_json(&resp));
        let _ = stdout.flush();
    }
}

/// Serialize a response to JSON.
fn resp_to_json(resp: &RuntimeResponse) -> String {
    let mut s = String::new();
    s.push_str(&format!("{{\"version\":{},", resp.version));
    s.push_str(&format!("\"request_id\":\"{}\\"", escape_json(&resp.request_id)));
    s.push_str(&format!("\"status\":\"{}\\"", escape_json(&resp.status)));
    match &resp.result {
        Some(r) => s.push_str(&format!(",\"result\":{}", r)),
        None => s.push_str(",\"result\":null"),
    }
    match &resp.error {
        Some(e) => s.push_str(&format!(",\"error\":\"{}\"", escape_json(e))),
        None => s.push_str(",\"error\":null"),
    }
    s.push('}');
    s
}

/// Escape a string for JSON output.
fn escape_json(s: &str) -> String {
    let mut out = String::new();
    for c in s.chars() {
        match c {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            _ => out.push(c),
        }
    }
    out
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_parse_simple_json() {
        let v = serde_value::parse(r#"{"version":1,"request_id":"abc"}"#).unwrap();
        assert_eq!(v.get("version").and_then(|v| v.as_f64()), Some(1.0));
        assert_eq!(v.get("request_id").and_then(|v| v.as_str()), Some("abc"));
    }

    #[test]
    fn test_vector_sum() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-1".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_value::parse(r#"{"values":[1.0,2.0,3.0]}"#).unwrap(),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp.result.unwrap().get("sum").and_then(|v| v.as_f64()).unwrap();
        assert!((sum - 6.0).abs() < 1e-9);
    }

    #[test]
    fn test_vector_dot() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-2".to_string(),
            operation: "rust_vector_dot".to_string(),
            payload: serde_value::parse(r#"{"a":[1.0,2.0],"b":[3.0,4.0]}"#).unwrap(),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let dot = resp.result.unwrap().get("dot").and_then(|v| v.as_f64()).unwrap();
        assert!((dot - 11.0).abs() < 1e-9);
    }

    #[test]
    fn test_vector_scale() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-3".to_string(),
            operation: "rust_vector_scale".to_string(),
            payload: serde_value::parse(r#"{"values":[1.0,2.0],"factor":3.0}"#).unwrap(),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
    }

    #[test]
    fn test_invalid_version() {
        let req = RuntimeRequest {
            version: 999,
            request_id: "test-4".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_value::Value::Null,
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
            operation: "unknown_op".to_string(),
            payload: serde_value::Value::Null,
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
            operation: "rust_vector_sum".to_string(),
            payload: serde_value::parse(r#"{"values":[]}"#).unwrap(),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "success");
        let sum = resp.result.unwrap().get("sum").and_then(|v| v.as_f64()).unwrap();
        assert!((sum - 0.0).abs() < 1e-9);
    }

    #[test]
    fn test_non_finite_rejected() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-7".to_string(),
            operation: "rust_vector_sum".to_string(),
            payload: serde_value::parse(r#"{"values":[1.0,"abc"]}"#).unwrap(),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
    }

    #[test]
    fn test_dot_length_mismatch() {
        let req = RuntimeRequest {
            version: 1,
            request_id: "test-8".to_string(),
            operation: "rust_vector_dot".to_string(),
            payload: serde_value::parse(r#"{"a":[1.0,2.0],"b":[3.0]}"#).unwrap(),
        };
        let resp = execute_request(&req);
        assert_eq!(resp.status, "error");
        assert!(resp.error.unwrap().contains("length mismatch"));
    }

    #[test]
    fn test_json_escape() {
        assert_eq!(escape_json("hello\"world"), "hello\\\"world");
        assert_eq!(escape_json("line\nbreak"), "line\\nbreak");
        assert_eq!(escape_json("back\\slash"), "back\\\\slash");
    }
}
