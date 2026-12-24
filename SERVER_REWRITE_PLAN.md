# Kế hoạch Tách lõi & Viết lại từng lớp (`rustdesk-server` — Strangler Pattern)

Mục tiêu: Tách `rustdesk-server` (`hbbs` / `hbbr`) khỏi các phụ thuộc client trong `libs/hbb_common` và các git fork cũ, tiến tới làm chủ hoàn toàn Data Plane & Control Plane mà vẫn giữ **tương thích 100% với RustDesk Client (1.x–1.5.5+)** trong suốt quá trình chuyển đổi.

---

## 1. Hiện trạng & Vấn đề cần xử lý

- **`rustdesk-server/libs/hbb_common/Cargo.toml`**: Kéo theo nhiều crate dành riêng cho client desktop (`tokio-socks` git fork, `dlopen`, `sysinfo`, `mac_address`, `machine-uid`, `winapi`, `osascript`, `rustls-platform-verifier`, `tokio-native-tls`, `proxy`, `keyboard`, `platform`, `stun`, ...).
- **`rustdesk-server/Cargo.toml`**:
  - Còn phụ thuộc git fork `async-speed-limit = { git = "https://github.com/open-trade/async-speed-limit" }`.
  - Còn dùng `sodiumoxide = "0.2"` (C-binding đã ngừng bảo trì).
- **Control Plane (`rustdesk-api` ↔ `hbbs`/`hbbr`)**:
  - Đang giao tiếp qua TCP text command trên cổng loopback `21115`/`21117` (`online-peers`, `stats`, `usage`, ...).
  - `hbbs` vẫn giữ SQLite riêng (`db_v2.sqlite3` trong `src/database.rs`) và `Arc<RwLock<HashMap<...>>>` trong `src/peer.rs`.

---

## 2. Lộ trình 4 pha (Strangler Pattern)

### Pha 1: Đóng băng hợp đồng giao tiếp & Lưới test tương thích
**Mục tiêu:** Mọi thay đổi ở các pha sau đều được kiểm chứng tự động bằng test wire-protocol, không đổi hành vi với client thật.

- Mở rộng `rendezvous_compat` thành bộ test chuẩn cho toàn bộ gói tin server xử lý:
  - `RegisterPk`, `RegisterPeer`, `PunchHoleRequest` / `PunchHoleResponse`, `RelayRequest` / `Response`, `OnlineRequest` / `Response`, `WebRtcSdpOffer` / `Answer`, `KeyExchange`, và `BytesCodec` framing.
- Khóa chuẩn giao tiếp điều khiển hiện tại giữa `rustdesk-api` và `hbbs`/`hbbr` (`127.0.0.1:21115`, `127.0.0.1:21117`).
- **Tiêu chí hoàn thành:** `cargo test` wire-protocol pass 100%, client thật kết nối trực tiếp P2P và relay qua `hbbs`/`hbbr` ổn định.

---

### Pha 2: Tách Wire Protocol Crate tối giản (`crates/rd-proto`)
**Mục tiêu:** Cắt đứt sự phụ thuộc của `hbbs`/`hbbr` vào `libs/hbb_common`, loại bỏ toàn bộ crate client và git fork không cần thiết.

- Tạo crate nội bộ `rustdesk-server/crates/rd-proto` chỉ chứa đúng 4 thành phần server cần:
  1. `protos/`: `rendezvous.proto`, `message.proto` + `build.rs` dùng `protobuf-codegen`.
  2. `codec.rs`: `BytesCodec` (var-length framing 1–4 byte + giới hạn `max_packet_length`).
  3. `transport.rs`: `FramedStream` (TCP) và `FramedSocket` (UDP) thuần `tokio` / `tokio-util` (không kéo `proxy` hay `tokio-socks`).
  4. `crypto.rs`: Wrapper ký/xác thực `SignedId` và đọc/tạo `id_ed25519` (giai đoạn đầu bọc `sodiumoxide` để giữ tương thích tuyệt đối).
- Chuyển `rustdesk-server/Cargo.toml` sang dùng `rd-proto` thay cho `hbb_common`.
- **Tiêu chí hoàn thành:** Binary `hbbs` và `hbbr` build sạch không còn `hbb_common`, `tokio-socks`, `dlopen`, `sysinfo`, `winapi`, `osascript`, `rustls-platform-verifier`.

---

### Pha 3: Viết lại Data Plane theo từng service (`hbbr` trước, `hbbs` sau)

#### Bước 3A — Viết lại `hbbr` (Relay Engine)
- `src/relay_server.rs` ít trạng thái nhất nên thay thế trước để giảm rủi ro.
- Thay `async-speed-limit` (git fork) bằng rate-limiter thuần Tokio / token-bucket nội bộ.
- Bổ sung:
  - Đếm byte và thống kê lưu lượng chính xác theo từng session/IP.
  - Timeout cho kết nối nhàn rỗi, đóng kết nối sạch khi bị thu hồi quyền.
  - Hook kiểm tra quyền/quota từ Control Plane (`rustdesk-api`).

#### Bước 3B — Viết lại `hbbs` (Rendezvous & Peer State Engine)
Tách rõ 3 tầng:
1. **Network Ingress (`udp` / `tcp` / `ws`)**: Lọc gói tin sai định dạng, rate-limit theo IP ngay ở biên trước khi chạm vào state.
2. **Peer Registry (sharded `RwLock` / `DashMap`)**: Giảm lock contention khi nhiều peer heartbeat đồng thời; phát sự kiện `peer_online` / `peer_offline` sang `rustdesk-api`.
3. **Persistence (`database.rs`)**: Gom batch/debounce ghi xuống SQLite WAL bất đồng bộ để tránh nghẽn luồng mạng khi cập nhật peer.

- **Tiêu chí hoàn thành:** Chạy song song kiểm chứng trên `docker-compose.yml`, tất cả luồng P2P direct, NAT hole punching, WebSocket `/ws/id` & `/ws/relay`, và relay hoạt động ổn định với client 1.3.x–1.5.5+.

---

### Pha 4: Thuần hóa Crypto & Hợp nhất Control Plane
- Thay `sodiumoxide 0.2` bằng crate thuần Rust (`ed25519-dalek`, `crypto_box` / `xsalsa20poly1305`) để bỏ hoàn toàn phụ thuộc C (`libsodium`) và tối ưu build static musl.
- Nâng cấp kênh điều khiển `rustdesk-api` ↔ `hbbs`/`hbbr` từ TCP text command (`21115`/`21117`) sang **Unix Domain Socket + JSON/gRPC nội bộ**:
  - Đẩy sự kiện `online`/`offline` tức thời sang SSE của `rustdesk-api` (không cần polling).
  - Hỗ trợ lệnh chủ động từ Web Admin: `kick` session, chặn IP động, giới hạn băng thông, và thống kê tỷ lệ **P2P Direct vs Relay** theo thời gian thực.

---

## 3. Điểm bắt đầu khuyến nghị
1. Khởi tạo **Pha 1 + Pha 2**: tạo `rustdesk-server/crates/rd-proto`, mở rộng test `rendezvous_compat`, và chuyển `hbbr` sang dùng `rd-proto` trước để kiểm chứng.
