// https://tools.ietf.org/rfc/rfc5128.txt
// https://blog.csdn.net/bytxl/article/details/44344855

use flexi_logger::*;
use hbb_common::{bail, config::RENDEZVOUS_PORT, ResultType};
use hbbs::{common::*, *};

const RMEM: usize = 0;

fn main() -> ResultType<()> {
    let _logger = Logger::try_with_env_or_str("info")?
        .log_to_stdout()
        .format(opt_format)
        .write_mode(WriteMode::Async)
        .start()?;
    let args = vec![
        clap::Arg::new("config")
            .short('c')
            .long("config")
            .value_name("FILE")
            .help("Sets a custom config file"),
        clap::Arg::new("port")
            .short('p')
            .long("port")
            .value_name("NUMBER")
            .default_value("21116")
            .help("Sets the listening port"),
        clap::Arg::new("serial")
            .short('s')
            .long("serial")
            .value_name("NUMBER")
            .default_value("0")
            .help("Sets configure update serial number"),
        clap::Arg::new("rendezvous-servers")
            .short('R')
            .long("rendezvous-servers")
            .value_name("HOSTS")
            .help("Sets rendezvous servers, separated by comma"),
        clap::Arg::new("software-url")
            .short('u')
            .long("software-url")
            .value_name("URL")
            .help("Sets download url of RustDesk software of newest version"),
        clap::Arg::new("relay-servers")
            .short('r')
            .long("relay-servers")
            .value_name("HOST")
            .help("Sets the default relay servers, separated by comma"),
        clap::Arg::new("rmem")
            .short('M')
            .long("rmem")
            .value_name("NUMBER")
            .default_value("0")
            .help("Sets UDP recv buffer size"),
        clap::Arg::new("mask")
            .long("mask")
            .value_name("MASK")
            .help("Determine if the connection comes from LAN, e.g. 192.168.0.0/16"),
        clap::Arg::new("key")
            .short('k')
            .long("key")
            .value_name("KEY")
            .help("Only allow the client with the same key"),
        clap::Arg::new("must-login")
            .long("must-login")
            .value_name("Y|N")
            .help("Only allow the client with login"),
    ];
    init_args(args, "hbbs", "RustDesk ID/Rendezvous Server");
    let port = get_arg_or("port", RENDEZVOUS_PORT.to_string()).parse::<i32>()?;
    if port < 3 {
        bail!("Invalid port");
    }
    let rmem = get_arg("rmem").parse::<usize>().unwrap_or(RMEM);
    let serial: i32 = get_arg("serial").parse().unwrap_or(0);
    crate::common::check_software_update();
    RendezvousServer::start(port, serial, &get_arg_or("key", "-".to_owned()), rmem)?;
    Ok(())
}
