# stringeex-api-client

CLI nhỏ gọn (viết bằng Go, chỉ dùng thư viện chuẩn) để **export dữ liệu từ StringeeX REST API**: tự ký JWT (HS256) từ API key rồi lấy dữ liệu lịch sử cuộc gọi / ticket / contact / file ghi âm. Hữu ích để kiểm tra nhanh cấu trúc dữ liệu (schema) trước khi build importer, hoặc trích xuất dữ liệu theo lô.

## Yêu cầu

- [Go](https://go.dev/dl/) 1.21 trở lên
- Một cặp **API key** của portal StringeeX (`api_key_id` + `secret`), auth kiểu `rest_api`. Tạo/tra trong phần quản lý API key của portal StringeeX.

## Cài đặt / Build

```bash
git clone https://github.com/chinhstringee/stringeex-api-client.git
cd stringeex-api-client
go build -o stringeex .
```

Sau khi build sẽ có binary `stringeex` trong thư mục hiện tại.

## Cấu hình xác thực

Tool đọc credential theo thứ tự ưu tiên: **flag > biến môi trường > file `.env`** (cùng thư mục binary hoặc thư mục hiện tại).

Cách nhanh nhất là dùng `.env`:

```bash
cp .env.example .env
# rồi điền STRINGEEX_SID và STRINGEEX_SECRET
```

| Biến môi trường | Flag | Ý nghĩa |
|---|---|---|
| `STRINGEEX_SID` | `--sid` | `api_key_id` (id của API key) |
| `STRINGEEX_SECRET` | `--secret` | Secret của API key |
| `STRINGEEX_PORTAL` | `--portal` | `portal_id` — tùy chọn, chỉ cần khi portal bật whitelist IP |
| `STRINGEEX_BASE_URL` | `--base-url` | Mặc định `https://api.stringeex.com/` |

> ⚠️ File `.env` chứa secret thật — **không commit lên git** (đã có sẵn trong `.gitignore`).

## Sử dụng

```
stringeex <command> [flags]
```

### Các command

| Command | Endpoint | Chức năng |
|---|---|---|
| `token` | — | In JWT đã ký (để tự curl kiểm tra) |
| `get <path>` | endpoint bất kỳ | GET một endpoint, in JSON đẹp |
| `call-history` | `v1/call/history` | Lấy lịch sử cuộc gọi (hỗ trợ lọc theo thời gian) |
| `ticket` | `v1/ticket` | Lấy danh sách ticket |
| `contact` | `v1/contact` | Lấy danh sách contact |
| `recording <callId>` | `v1/recordfile/play` | Tải file ghi âm về (tự nhận đuôi file từ Content-Type) |

### Flag chung (áp dụng cho mọi command)

| Flag | Mặc định | Ý nghĩa |
|---|---|---|
| `--sid` / `--secret` / `--portal` / `--base-url` | (xem bảng trên) | Ghi đè credential |
| `--ttl` | `3600` | Thời gian sống của token (giây) |
| `--timeout` | `60` | Timeout HTTP (giây) |

### Flag cho command dạng danh sách (`call-history` / `ticket` / `contact`)

| Flag | Mặc định | Ý nghĩa |
|---|---|---|
| `--limit N` | `20` | Số bản ghi mỗi trang |
| `--all` | tắt | Lấy **tất cả** bản ghi qua con trỏ `search_after` (vượt giới hạn 10.000) |
| `--max N` | `0` | Dùng kèm `--all`: dừng sau N bản ghi (0 = không giới hạn) |
| `--schema` | tắt | In tóm tắt schema (tên field / kiểu / độ hiện diện / giá trị mẫu) thay vì dữ liệu thô |
| `--query k=v` | — | Thêm tham số lọc, lặp lại được |
| `--out file` | stdout | Ghi JSON ra file |

Riêng `call-history` hỗ trợ lọc theo thời gian (timezone `Asia/Ho_Chi_Minh`):

| Flag | Ý nghĩa |
|---|---|
| `--days N` | N ngày gần nhất |
| `--from-date YYYY-MM-DD` / `--to-date YYYY-MM-DD` | Khoảng ngày |
| `--from` / `--to` | Mốc thời gian epoch (mili giây) |

## Ví dụ

```bash
# In token để tự kiểm tra bằng curl
stringeex token

# Lịch sử cuộc gọi 7 ngày gần nhất, 5 bản ghi, xem schema
stringeex call-history --days 7 --limit 5 --schema

# Lấy TẤT cả ticket, ghi ra file
stringeex ticket --all --out tickets.json

# Contact với bộ lọc tùy ý
stringeex contact --limit 3 --query status=1

# Gọi endpoint bất kỳ
stringeex get v1/ticket/count --query status=0

# Tải file ghi âm của một cuộc gọi
stringeex recording call-xxxxxxxx
```

## Cách hoạt động

1. Ký JWT HS256: payload gồm `api_key_id`, `rest_api=true`, `exp`, ký bằng secret của API key (kèm `portal_id` nếu có).
2. Gọi REST API kèm header `X-Stringee-Auth: <token>`.
3. Với command danh sách: phân trang theo `page`, hoặc dùng con trỏ ES `search_after` (`version=2`) khi bật `--all` để vượt giới hạn 10.000 bản ghi.

## Giấy phép

Dùng nội bộ / mục đích tích hợp. Chỉ tương tác với REST API công khai của StringeeX.
