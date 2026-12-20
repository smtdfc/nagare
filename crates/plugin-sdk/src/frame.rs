use tokio::io::{AsyncRead, AsyncReadExt, AsyncWrite, AsyncWriteExt};

use crate::errors::PluginError;

const MAX_MESSAGE_SIZE: u32 = 16 * 1024 * 1024; // 16 MB

pub async fn read_frame<R: AsyncRead + Unpin>(r: &mut R) -> Result<Vec<u8>, PluginError> {
    let mut len_buf = [0u8; 4];
    r.read_exact(&mut len_buf).await?;
    let msg_len = u32::from_be_bytes(len_buf);
    if msg_len > MAX_MESSAGE_SIZE {
        return Err(PluginError::PayloadTooLarge);
    }
    let mut buf = vec![0u8; msg_len as usize];
    r.read_exact(&mut buf).await?;
    Ok(buf)
}

pub async fn write_frame<W: AsyncWrite + Unpin>(w: &mut W, data: &[u8]) -> Result<(), PluginError> {
    let len = u32::try_from(data.len()).map_err(|_| PluginError::PayloadTooLarge)?;
    if len > MAX_MESSAGE_SIZE {
        return Err(PluginError::PayloadTooLarge);
    }
    w.write_all(&len.to_be_bytes()).await?;
    w.write_all(data).await?;
    w.flush().await?;
    Ok(())
}
