use std::net::{IpAddr, Ipv4Addr, Ipv6Addr, SocketAddr};

pub const RELAY_PORT: i32 = 21117;
pub const RENDEZVOUS_PORT: i32 = 21116;

pub struct Config;

impl Config {
    #[inline]
    pub fn get_any_listen_addr(is_ipv4: bool) -> SocketAddr {
        if is_ipv4 {
            SocketAddr::new(IpAddr::V4(Ipv4Addr::UNSPECIFIED), 0)
        } else {
            SocketAddr::new(IpAddr::V6(Ipv6Addr::UNSPECIFIED), 0)
        }
    }
}
