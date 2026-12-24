use crate::ResultType;
use anyhow::{anyhow, Context};
use bytes::{Bytes, BytesMut};
use futures::{SinkExt, StreamExt};
use protobuf::Message;
use socket2::{Domain, Socket, Type};
use std::net::SocketAddr;
use tokio::net::{lookup_host, ToSocketAddrs, UdpSocket};
use tokio_util::{codec::BytesCodec, udp::UdpFramed};

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum TargetAddr {
    Ip(SocketAddr),
}

impl From<SocketAddr> for TargetAddr {
    fn from(addr: SocketAddr) -> Self {
        Self::Ip(addr)
    }
}

impl From<TargetAddr> for SocketAddr {
    fn from(addr: TargetAddr) -> Self {
        match addr {
            TargetAddr::Ip(s) => s,
        }
    }
}

pub enum FramedSocket {
    Direct(UdpFramed<BytesCodec>),
}

fn new_socket(addr: SocketAddr, reuse: bool, buf_size: usize) -> Result<Socket, std::io::Error> {
    let socket = match addr {
        SocketAddr::V4(..) => Socket::new(Domain::IPV4, Type::DGRAM, None),
        SocketAddr::V6(..) => Socket::new(Domain::IPV6, Type::DGRAM, None),
    }?;
    if reuse {
        #[cfg(all(unix, not(target_os = "illumos")))]
        socket.set_reuse_port(true).ok();
        socket.set_reuse_address(true).ok();
    }
    socket.set_nonblocking(true)?;
    if buf_size > 0 {
        socket.set_recv_buffer_size(buf_size).ok();
    }
    log::debug!(
        "Receive buf size of udp {}: {:?}",
        addr,
        socket.recv_buffer_size()
    );
    if addr.is_ipv6() && addr.ip().is_unspecified() && addr.port() > 0 {
        socket.set_only_v6(false).ok();
    }
    socket.bind(&addr.into())?;
    Ok(socket)
}

impl FramedSocket {
    pub async fn new<T: ToSocketAddrs>(addr: T) -> ResultType<Self> {
        Self::new_reuse(addr, false, 0).await
    }

    pub async fn new_reuse<T: ToSocketAddrs>(
        addr: T,
        reuse: bool,
        buf_size: usize,
    ) -> ResultType<Self> {
        let addr = lookup_host(&addr)
            .await?
            .next()
            .context("could not resolve to any address")?;
        Ok(Self::Direct(UdpFramed::new(
            UdpSocket::from_std(new_socket(addr, reuse, buf_size)?.into())?,
            BytesCodec::new(),
        )))
    }

    #[inline]
    pub async fn send(
        &mut self,
        msg: &impl Message,
        addr: impl Into<TargetAddr>,
    ) -> ResultType<()> {
        let TargetAddr::Ip(addr) = addr.into();
        let send_data = Bytes::from(msg.write_to_bytes()?);
        match self {
            Self::Direct(f) => f.send((send_data, addr)).await?,
        }
        Ok(())
    }

    #[inline]
    pub async fn send_bytes(
        &mut self,
        bytes: Bytes,
        addr: impl Into<TargetAddr>,
    ) -> ResultType<()> {
        let TargetAddr::Ip(addr) = addr.into();
        match self {
            Self::Direct(f) => f.send((bytes, addr)).await?,
        }
        Ok(())
    }

    #[inline]
    pub async fn send_raw(
        &mut self,
        msg: &'static [u8],
        addr: impl Into<TargetAddr>,
    ) -> ResultType<()> {
        let TargetAddr::Ip(addr) = addr.into();
        match self {
            Self::Direct(f) => f.send((Bytes::from(msg), addr)).await?,
        }
        Ok(())
    }

    #[inline]
    pub async fn next(&mut self) -> Option<ResultType<(BytesMut, TargetAddr)>> {
        match self {
            Self::Direct(f) => match f.next().await {
                Some(Ok((data, addr))) => Some(Ok((data, TargetAddr::Ip(addr)))),
                Some(Err(e)) => Some(Err(anyhow!(e))),
                None => None,
            },
        }
    }

    #[inline]
    pub async fn next_timeout(&mut self, ms: u64) -> Option<ResultType<(BytesMut, TargetAddr)>> {
        if let Ok(res) =
            tokio::time::timeout(std::time::Duration::from_millis(ms), self.next()).await
        {
            res
        } else {
            None
        }
    }

    pub fn local_addr(&self) -> Option<SocketAddr> {
        let Self::Direct(x) = self;
        x.get_ref().local_addr().ok()
    }
}
