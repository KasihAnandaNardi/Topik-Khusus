# Smart E-Commerce Order System

## Identitas Pembuat (Mahasiswa)
- Nama Lengkap: [Nama Lengkap]
- NIM/NPM: [NIM/NPM]
- Program Studi / Kelas: [Program Studi / Kelas]
- Mata Kuliah: [Mata Kuliah]

## Deskripsi Proyek & Latar Belakang
Smart E-Commerce Order System adalah evolusi dari aplikasi "Basic Inventory API" yang semula bersifat monolitik dan hanya menangani manajemen inventaris.

Sistem ini dibangun dengan **Golang** dan menggunakan **RabbitMQ** untuk pemrosesan asinkron. Tujuan utamanya adalah meng-handle beban transaksi tinggi dengan memisahkan penerimaan order dan pemenuhan order.

## Arsitektur Sistem
Arsitektur utama dibagi menjadi dua modul:
1. `/order-publisher`: service HTTP yang menerima pesanan pelanggan (`POST /orders`), validasi input, kemudian mem-publish event ke RabbitMQ.
2. `/fulfillment-consumer`: daemon worker background yang mendengarkan message queue, memproses event, dan menjalankan tugas fulfillment.

Kedua modul terhubung melalui Message Queue (RabbitMQ) dengan `exchange` utama (`ecommerce_exchange`) dan routing key berbeda (`order.payment`, `order.inventory`, `order.shipping`).

## Fitur Utama (Tugas Consumer)
Fulfillment Consumer memiliki 3 tugas utama:
- **Payment Verification**: memverifikasi status pembayaran.
- **Inventory Update**: meng-update stok gudang sesuai order.
- **Shipping Notification**: mengirim notifikasi pengiriman ke pelanggan.

## Getting Started

### 1. Instalasi RabbitMQ
- Ikuti dokumentasi resmi: https://www.rabbitmq.com/download.html
- Untuk Linux/Windows/MacOS:
  - install RabbitMQ dan Erlang.
  - jalankan RabbitMQ server:
    - Windows: `rabbitmq-server`.
    - MacOS (Homebrew): `brew services start rabbitmq`.
    - Linux: `sudo systemctl start rabbitmq-server`.

- Verifikasi:
  - `rabbitmqctl status`
  - Dashboard management: `http://localhost:15672` (username/password default: guest/guest)

### 2. Menjalankan Order Publisher API
1. Masuk ke folder publisher:
   ```bash
   cd publisher
   go mod tidy
   go run main.go
   ```
2. API akan berjalan pada `http://localhost:8080`.
3. Contoh request:
   ```bash
   curl -X POST http://localhost:8080/orders \
     -H 'Content-Type: application/json' \
     -d '{"orderId":"123","customerId":"C001","items":[{"productId":"P001","quantity":2}],"total":100.0,"taskType":"payment","address":"Jl. Contoh"}'
   ```

### 3. Menjalankan Fulfillment Consumer Worker
1. Masuk ke folder consumer:
   ```bash
   cd consumer
   go mod tidy
   go run consumer.go
   ```
2. Worker akan mendengarkan queue `payment_queue`, `inventory_queue`, dan `shipping_queue`, kemudian memproses event sesuai routing key.

## Dokumentasi Tambahan
- `docs/product.md`
- `docs/architecture.md`
- `agent/agent-rules.md`
- `workflows/implement-rabbitmq.md`

---

> Pastikan RabbitMQ berjalan sebelum memulai kedua service di atas untuk menghindari gagal koneksi.
