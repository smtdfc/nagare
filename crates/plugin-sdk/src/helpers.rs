use serde::de::DeserializeOwned;

use crate::{contracts::Payload, errors::PluginError};

pub fn get_data<T>(payload: &Payload) -> Result<T, PluginError>
where
    T: DeserializeOwned,
{
    if payload.data.is_null() {
        return Err(PluginError::InvalidPayload(
            "payload data is nil".to_string(),
        ));
    }
    serde_json::from_value(payload.data.clone()).map_err(PluginError::JsonPayload)
}

#[cfg(test)]
mod tests {
    use serde::Deserialize;

    use super::*;

    #[derive(Debug, Deserialize, PartialEq)]
    struct Sample {
        message: String,
    }

    #[test]
    fn get_data_decodes_payload() {
        let payload = Payload {
            event: "test.event".to_string(),
            data: serde_json::json!({ "message": "hello" }),
            request_id: "req-1".to_string(),
        };
        let decoded: Sample = get_data(&payload).unwrap();
        assert_eq!(decoded.message, "hello");
    }

    #[test]
    fn get_data_rejects_null_data() {
        let payload = Payload {
            event: "test.event".to_string(),
            data: serde_json::Value::Null,
            request_id: "req-1".to_string(),
        };
        let decoded: Result<Sample, _> = get_data(&payload);
        assert!(decoded.is_err());
    }
}
