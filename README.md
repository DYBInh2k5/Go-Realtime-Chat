# Go Realtime Chat

Web chat realtime bằng Go, WebSocket, nhiều phòng chat và lưu lịch sử tin nhắn bằng SQLite.

## Chạy dự án

```powershell
go mod tidy
go run .
```

Mở trình duyệt tại:

```text
http://localhost:8080
```

## Cấu hình

- `ADDR`: địa chỉ server, mặc định `:8080`
- `DB_PATH`: file SQLite, mặc định `chat.db`

Ví dụ:

```powershell
$env:ADDR=":9090"; go run .
```

## Tính năng

- WebSocket endpoint tại `/ws`
- Tham gia phòng bằng query `room` và `username`
- Broadcast tin nhắn trong cùng phòng
- Tự gửi lại 20 tin nhắn gần nhất khi vào phòng
- API xem 50 tin nhắn gần nhất: `/api/rooms/{room}`
- UI web đơn giản tại `/`

