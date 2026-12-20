use std::net::IpAddr;

/// Whether a host, as a URL or a `Host` header writes it without its port, is this computer.
pub fn is_this_computer(host: &str) -> bool {
    let address = host.trim_matches(['[', ']']); // As an IPv6 address is written in a URL.
    host == "localhost" || address.parse().is_ok_and(|ip: IpAddr| ip.is_loopback())
}
