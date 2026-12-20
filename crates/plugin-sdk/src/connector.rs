use std::sync::Arc;

use crate::{
    contracts::Payload,
    errors::PluginError,
    frame::{read_frame, write_frame},
};
use interprocess::local_socket::{GenericFilePath, ToFsName, tokio::prelude::*};
use serde::Serialize;
use tokio::sync::{Mutex, mpsc};
use tokio_util::sync::CancellationToken;

pub struct DoneSignal;
pub struct Connector {
    conn: Arc<Mutex<Option<Arc<LocalSocketStream>>>>,
    done_tx: mpsc::UnboundedSender<DoneSignal>,
    done_rx: Arc<Mutex<mpsc::UnboundedReceiver<DoneSignal>>>,
    mu: Mutex<()>,
    stop: CancellationToken,
}

impl Connector {
    pub fn new() -> Self {
        let (tx, rx) = mpsc::unbounded_channel::<DoneSignal>();
        Self {
            conn: Arc::new(Mutex::new(None)),
            done_tx: tx,
            done_rx: Arc::new(Mutex::new(rx)),
            mu: Mutex::new(()),
            stop: CancellationToken::new(),
        }
    }

    pub async fn connect(
        &self,
        socket_path: &str,

        sender: mpsc::UnboundedSender<Payload>,
    ) -> Result<(), PluginError> {
        let name = socket_path
            .to_fs_name::<GenericFilePath>()
            .map_err(|e| PluginError::SocketPath(e.to_string()))?;
        let conn = LocalSocketStream::connect(name)
            .await
            .map_err(|e| PluginError::SocketConnection(e.to_string()))?;

        let shared_conn = Arc::new(conn);

        tokio::spawn(Self::listen_loop(
            shared_conn.clone(),
            self.stop.clone(),
            self.done_tx.clone(),
            sender,
        ));
        *self.conn.lock().await = Some(shared_conn);
        Ok(())
    }

    pub async fn wait(&self, cancel_token: &CancellationToken) -> Result<(), PluginError> {
        let mut rx = self.done_rx.lock().await;
        tokio::select! {
            _= cancel_token.cancelled() => Err(PluginError::Cancelled),
            _ = rx.recv() =>{
                    Ok(())
            },
        }
    }

    async fn listen_loop(
        conn: Arc<LocalSocketStream>,
        stop: CancellationToken,
        done_tx: mpsc::UnboundedSender<DoneSignal>,
        sender: mpsc::UnboundedSender<Payload>,
    ) -> Result<(), PluginError> {
        let mut r = &*conn;
        loop {
            let msg = tokio::select! {
                _ = stop.cancelled() => break,
                res = read_frame(&mut r) => match res {
                    Ok(m) => m,
                    Err(_) => break,
                },
            };

            let payload: Payload = match serde_json::from_slice(&msg) {
                Ok(p) => p,
                Err(_) => continue,
            };

            if sender.send(payload).is_err() {
                break;
            }
        }
        let _ = done_tx.send(DoneSignal);
        Ok(())
    }

    pub async fn send<T: Serialize>(
        &self,
        event: &str,
        data: T,
        request_id: &str,
    ) -> Result<(), PluginError> {
        let _g = self.mu.lock().await;
        let conn = match &*self.conn.lock().await {
            Some(c) => c.clone(),
            None => return Err(PluginError::ConnectionNotEstablished),
        };

        let payload = Payload {
            event: event.to_owned(),
            data: serde_json::to_value(data)?,
            request_id: request_id.to_owned(),
        };

        let payload_bytes = serde_json::to_vec(&payload)?;
        let mut r = conn.as_ref();
        write_frame(&mut r, &payload_bytes).await?;
        Ok(())
    }

    pub async fn close(&self) -> Result<(), PluginError> {
        self.stop.cancel();
        let _g = self.mu.lock().await;
        *self.conn.lock().await = None;
        Ok(())
    }
}

impl Default for Connector {
    fn default() -> Self {
        Self::new()
    }
}
