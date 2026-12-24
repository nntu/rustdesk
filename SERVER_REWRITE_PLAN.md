# Kế hoạch Tổng hợp: Tách lõi `rustdesk-server` & Củng cố `rustdesk-api`

Tài liệu này tổng hợp kế hoạch đã chốt sau khi rà soát phản biện kiến trúc cho toàn hệ thống (`rustdesk-server`, `rustdesk-api`, `rustdesk-api-web`).

---

## 1. Các quyết định kiến trúc đã chốt

1. **Giữ `hbbs` và `hbbr` là 2 tiến trình/container riêng**
   - Không gộp chung thành 1 binary để cô lập bán kính sự cố (*blast radius*): nếu `hbbr` (Relay, băng thông nặng) gặp sự cố hoặc quá tải, `hbbs` (Rendezvous) vẫn chạy độc lập để **bảo vệ luồng P2P Direct**.
2. **Không viết lại toàn bộ `hbbs`/`hbbr` từ đầu**
   - Chỉ tách lớp Wire Protocol (`crates/rd-proto`) để loại bỏ phụ thuộc client trong `libs/hbb_common` và giảm thời gian build, tránh rủi ro *protocol drift* với RustDesk Client 1.5.5+.
   - Chỉ cân nhắc viết lại từng engine khi đo được nút thắt hiệu năng thực tế trên production.
3. **Chưa đưa Redis vào `docker-compose.yml` ở mô hình 1 server**
   - Giao tiếp hiện tại qua loopback `127.0.0.1` (`network_mode: "service:hbbs"`) đủ nhanh và gọn.
   - Giữ kiến trúc mở (`go-redis/v9` đã có sẵn trong `rustdesk-api`) để chỉ bật Redis khi scale ngang nhiều node hoặc cần giữ state rate-limit qua mỗi lần restart.

---

## 2. Những hạng mục đã hoàn thành

- **`rustdesk-server` (1.1.16):**
  - Đồng bộ crate, bật SQLite WAL + RAM pragmas, thêm lệnh loopback `online-peers` (`op`) trong `hbbs` trên cổng `21115`.
  - Mở bind loopback `127.0.0.1:21114`, `21118`, `21119` trong `docker-compose.yml` cho Cloudflare Tunnel (`/`, `/ws/id`, `/ws/relay`).
- **`rustdesk-api` & `rustdesk-api-web`:**
  - Trạng thái thiết bị `hbbs_online` thời gian thực từ `hbbs` + **SSE** (`GET /admin/my/peer/events`, giới hạn tối đa 3 stream/user).
  - Endpoint thống kê runtime `GET /admin/rustdesk/stats` (`hbbs` + `hbbr`).
  - Bảo mật **2FA TOTP** cho Web Admin: mã hóa `totp_secret` bằng AES-256-GCM, chống replay theo `totp_last_step`, và 8 **Recovery Codes** dùng 1 lần (SHA-256).

---

## 3. Lộ trình thực hiện tiếp theo (Strangler Pattern rút gọn)

### Pha 1: Khóa lưới test tương thích giao thức
- Mở rộng `rendezvous_compat` để bao phủ đầy đủ các gói tin server xử lý (`RegisterPk`, `RegisterPeer`, `PunchHole*`, `Relay*`, `Online*`, `WebRtcSdp*`, `KeyExchange`, `BytesCodec`).
- **Mục tiêu:** Mọi thay đổi ở Pha 2 và Pha 3 đều phải pass 100% bộ test này.

### Pha 2: Tách Wire Protocol Crate tối giản (`rustdesk-server/crates/rd-proto`)
- Rút đúng 4 phần server cần khỏi `libs/hbb_common`:
  1. `protos/` (`rendezvous.proto`, `message.proto` + `protobuf-codegen`).
  2. `codec.rs` (`BytesCodec` + `max_packet_length`).
  3. `transport.rs` (`FramedStream` TCP + `FramedSocket` UDP thuần `tokio`, bỏ `tokio-socks`, `proxy`).
  4. `crypto.rs` (ký/verify `SignedId` và `id_ed25519`).
- Chuyển `rustdesk-server/Cargo.toml` sang phụ thuộc `rd-proto`, loại bỏ hoàn toàn các crate desktop (`dlopen`, `sysinfo`, `mac_address`, `machine-uid`, `winapi`, `osascript`, `rustls-platform-verifier`).

### Pha 3: Tối ưu độc lập (Chỉ làm theo số liệu đo thực tế)
- **Thay git fork & C-binding cũ:**
  - Thay `async-speed-limit` (git fork) trong `hbbr` bằng rate-limiter thuần Tokio.
  - Thay `sodiumoxide 0.2` bằng pure-Rust (`ed25519-dalek` + `crypto_box`) để bỏ `libsodium`.
- **Nâng cấp Control Plane `rustdesk-api` ↔ `hbbs`/`hbbr` (tùy chọn):**
  - Chuyển từ TCP text command (`21115`/`21117`) sang Unix Domain Socket + JSON để hỗ trợ push event tức thời, lệnh `kick` peer, và đo tỷ lệ **P2P Direct vs Relay** trên Dashboard.
  - Chỉ bật Redis nếu mở rộng lên nhiều node hoặc cần giữ `LoginLimiter` / `ip-blocker` qua các lần restart.
