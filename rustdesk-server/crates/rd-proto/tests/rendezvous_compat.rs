use rd_proto::{
    bytes::{Bytes, BytesMut},
    bytes_codec::BytesCodec,
    protobuf::Message,
    rendezvous_proto::{
        register_pk_response, relay_response, rendezvous_message, ConnType, IceCandidate,
        KeyExchange, OnlineRequest, OnlineResponse, PunchHole, PunchHoleRequest,
        PunchHoleResponse, RegisterPeer, RegisterPeerResponse, RegisterPk, RegisterPkResponse,
        RelayResponse, RendezvousMessage, RequestRelay,
    },
    stun::*,
    tokio_util::codec::{Decoder, Encoder},
};

#[test]
fn client_1_4_7_registration_fields_round_trip() {
    let mut message = RendezvousMessage::new();
    message.set_register_pk(RegisterPk {
        id: "123456789".to_owned(),
        uuid: vec![1, 2, 3].into(),
        pk: vec![4, 5, 6].into(),
        no_register_device: true,
        ..Default::default()
    });

    let decoded = RendezvousMessage::parse_from_bytes(&message.write_to_bytes().unwrap()).unwrap();
    let Some(rendezvous_message::Union::RegisterPk(register_pk)) = decoded.union else {
        panic!("expected register_pk");
    };
    assert!(register_pk.no_register_device);

    let response = RegisterPkResponse {
        result: register_pk_response::Result::NOT_DEPLOYED.into(),
        ..Default::default()
    };
    assert_eq!(
        response.result.enum_value().unwrap(),
        register_pk_response::Result::NOT_DEPLOYED
    );
}

#[test]
fn client_1_4_7_punch_fields_round_trip() {
    let mut message = RendezvousMessage::new();
    message.set_punch_hole_request(PunchHoleRequest {
        id: "987654321".to_owned(),
        conn_type: ConnType::TERMINAL.into(),
        udp_port: 32116,
        force_relay: true,
        upnp_port: 32117,
        socket_addr_v6: vec![7, 8, 9].into(),
        ..Default::default()
    });

    let decoded = RendezvousMessage::parse_from_bytes(&message.write_to_bytes().unwrap()).unwrap();
    let Some(rendezvous_message::Union::PunchHoleRequest(request)) = decoded.union else {
        panic!("expected punch_hole_request");
    };
    assert_eq!(request.conn_type.enum_value().unwrap(), ConnType::TERMINAL);
    assert_eq!(request.udp_port, 32116);
    assert!(request.force_relay);
    assert_eq!(request.upnp_port, 32117);
    assert_eq!(request.socket_addr_v6.as_ref(), &[7, 8, 9]);
}

#[test]
fn client_1_5_0_webrtc_ice_fields_round_trip() {
    let mut ph_req = RendezvousMessage::new();
    ph_req.set_punch_hole_request(PunchHoleRequest {
        id: "target_peer_123".to_owned(),
        webrtc_sdp_offer: "v=0\r\no=- 12345 2 IN IP4 127.0.0.1...".to_owned(),
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&ph_req.write_to_bytes().unwrap()).unwrap();
    let Some(rendezvous_message::Union::PunchHoleRequest(req)) = decoded.union else {
        panic!("expected PunchHoleRequest");
    };
    assert_eq!(req.webrtc_sdp_offer, "v=0\r\no=- 12345 2 IN IP4 127.0.0.1...");

    let mut ph = RendezvousMessage::new();
    ph.set_punch_hole(PunchHole {
        webrtc_sdp_offer: "v=0\r\no=- 12345 2 IN IP4 127.0.0.1...".to_owned(),
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&ph.write_to_bytes().unwrap()).unwrap();
    let Some(rendezvous_message::Union::PunchHole(punch)) = decoded.union else {
        panic!("expected PunchHole");
    };
    assert_eq!(punch.webrtc_sdp_offer, "v=0\r\no=- 12345 2 IN IP4 127.0.0.1...");

    let mut ph_resp = RendezvousMessage::new();
    ph_resp.set_punch_hole_response(PunchHoleResponse {
        webrtc_sdp_answer: "v=0\r\no=- 67890 2 IN IP4 127.0.0.1...".to_owned(),
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&ph_resp.write_to_bytes().unwrap()).unwrap();
    let Some(rendezvous_message::Union::PunchHoleResponse(resp)) = decoded.union else {
        panic!("expected PunchHoleResponse");
    };
    assert_eq!(resp.webrtc_sdp_answer, "v=0\r\no=- 67890 2 IN IP4 127.0.0.1...");

    let mut ice_msg = RendezvousMessage::new();
    ice_msg.set_ice_candidate(IceCandidate {
        id: "peer_b".to_owned(),
        session_key: "session_key_abc".to_owned(),
        candidate: "candidate:1 1 UDP 2130706431 192.168.1.100 50000 typ host".to_owned(),
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&ice_msg.write_to_bytes().unwrap()).unwrap();
    let Some(rendezvous_message::Union::IceCandidate(ice)) = decoded.union else {
        panic!("expected IceCandidate");
    };
    assert_eq!(ice.id, "peer_b");
    assert_eq!(ice.session_key, "session_key_abc");
    assert_eq!(
        ice.candidate,
        "candidate:1 1 UDP 2130706431 192.168.1.100 50000 typ host"
    );
}

#[test]
fn server_register_peer_relay_online_key_exchange_round_trip() {
    let mut reg_peer = RendezvousMessage::new();
    reg_peer.set_register_peer(RegisterPeer {
        id: "111222333".to_owned(),
        serial: 42,
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&reg_peer.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::RegisterPeer(p)) if p.id == "111222333" && p.serial == 42
    ));

    let mut reg_resp = RendezvousMessage::new();
    reg_resp.set_register_peer_response(RegisterPeerResponse {
        request_pk: true,
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&reg_resp.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::RegisterPeerResponse(r)) if r.request_pk
    ));

    let mut req_relay = RendezvousMessage::new();
    req_relay.set_request_relay(RequestRelay {
        id: "444555666".to_owned(),
        uuid: "uuid-relay-1".to_owned(),
        relay_server: "rd.ngoctuct.io.vn:21117".to_owned(),
        secure: true,
        conn_type: ConnType::DEFAULT_CONN.into(),
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&req_relay.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::RequestRelay(r)) if r.uuid == "uuid-relay-1" && r.secure
    ));

    let mut relay_resp = RendezvousMessage::new();
    relay_resp.set_relay_response(RelayResponse {
        uuid: "uuid-relay-1".to_owned(),
        relay_server: "rd.ngoctuct.io.vn:21117".to_owned(),
        refuse_reason: "ok".to_owned(),
        union: Some(relay_response::Union::Id("444555666".to_owned())),
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&relay_resp.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::RelayResponse(r)) if r.id() == "444555666" && r.uuid == "uuid-relay-1"
    ));

    let mut online_req = RendezvousMessage::new();
    online_req.set_online_request(OnlineRequest {
        id: "100".to_owned(),
        peers: vec!["200".to_owned(), "300".to_owned()],
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&online_req.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::OnlineRequest(o)) if o.peers.len() == 2
    ));

    let mut online_resp = RendezvousMessage::new();
    online_resp.set_online_response(OnlineResponse {
        states: vec![0b0000_0101].into(),
        ..Default::default()
    });
    let decoded =
        RendezvousMessage::parse_from_bytes(&online_resp.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::OnlineResponse(o)) if o.states.as_ref() == [0b0000_0101]
    ));

    let mut kx = RendezvousMessage::new();
    kx.set_key_exchange(KeyExchange {
        keys: vec![vec![1, 2, 3].into()],
        ..Default::default()
    });
    let decoded = RendezvousMessage::parse_from_bytes(&kx.write_to_bytes().unwrap()).unwrap();
    assert!(matches!(
        decoded.union,
        Some(rendezvous_message::Union::KeyExchange(k)) if k.keys.len() == 1
    ));
}

#[test]
fn bytes_codec_framing_and_max_packet_limit() {
    let mut codec = BytesCodec::new();
    codec.set_max_packet_length(1024);

    let payload = Bytes::from_static(b"hello-rustdesk-frame");
    let mut buf = BytesMut::new();
    codec.encode(payload.clone(), &mut buf).unwrap();

    let decoded = codec.decode(&mut buf).unwrap().expect("expected frame");
    assert_eq!(decoded.as_ref(), payload.as_ref());

    // Oversized packet must be rejected by max_packet_length
    let oversized = Bytes::from(vec![0u8; 2048]);
    let mut over_buf = BytesMut::new();
    codec.encode(oversized, &mut over_buf).unwrap();
    assert!(codec.decode(&mut over_buf).is_err());
}

#[test]
fn test_stun_packet_detection_and_binding_response_v4() {
    use std::net::{IpAddr, Ipv4Addr, SocketAddr};

    let tx_id = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12];
    let req = create_binding_request(tx_id);
    assert!(is_stun_packet(&req));

    let client_addr = SocketAddr::new(IpAddr::V4(Ipv4Addr::new(123, 45, 67, 89)), 54321);
    let resp = handle_stun_request(&req, client_addr).expect("STUN response generated");

    let mapped_addr = parse_xor_mapped_address(&resp).expect("Parsed XOR-MAPPED-ADDRESS");
    assert_eq!(mapped_addr, client_addr);
}

#[test]
fn test_stun_packet_detection_and_binding_response_v6() {
    use std::net::{IpAddr, Ipv6Addr, SocketAddr};

    let tx_id = [10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120];
    let req = create_binding_request(tx_id);
    assert!(is_stun_packet(&req));

    let client_addr = SocketAddr::new(
        IpAddr::V6(Ipv6Addr::new(0x2001, 0x0db8, 0x85a3, 0, 0, 0x8a2e, 0x0370, 0x7334)),
        43210,
    );
    let resp = handle_stun_request(&req, client_addr).expect("STUN response generated");

    let mapped_addr = parse_xor_mapped_address(&resp).expect("Parsed XOR-MAPPED-ADDRESS");
    assert_eq!(mapped_addr, client_addr);
}

#[test]
fn test_protobuf_not_confused_with_stun() {
    let mut message = RendezvousMessage::new();
    message.set_register_pk(RegisterPk {
        id: "123456789".to_owned(),
        ..Default::default()
    });
    let protobuf_bytes = message.write_to_bytes().unwrap();
    assert!(!is_stun_packet(&protobuf_bytes));
}
