# Arsitektur Smart E-Commerce Order System

## 1. Ringkasan
Arsitektur ini menerapkan model:
- Web servers (Order Publisher API)
- Message Queue (RabbitMQ)
- Workers (Fulfillment Consumer Worker)

Teknologi utama: **Golang**, **RabbitMQ**.
Dua referensi implementasi:
- Publisher: https://github.com/kusnadi8605/notification_publisher
- Consumer: https://github.com/kusnadi8605/notification_consumer

## 2. Komponen

### 2.1 Order Publisher API (Golang)
- Menggunakan framework web Go (misal `net/http`, `gin`, atau `fiber`).
- Endpoint: `POST /orders`.
- Validasi payload order.
- Mencetak event order ke RabbitMQ menggunakan exchange (topic/direct).
- Tanggapan HTTP: `202 Accepted` untuk berhasil masuk queue.

### 2.2 RabbitMQ
- Exchange: `orders_exchange` (tipe `topic`).
- Queue:
  - `payment_queue` (binding `order.payment`)
  - `inventory_queue` (binding `order.inventory`)
  - `shipping_queue` (binding `order.shipping`)
- Dead-letter queue: `order_dead_letter` untuk pesan gagal.

### 2.3 Fulfillment Consumer Worker (Golang)
- 1 service atau beberapa service worker terpisah.
- Masing-masing worker mendengarkan queue sesuai routing key:
  - `order.payment` -> Payment Verification
  - `order.inventory` -> Inventory Update
  - `order.shipping` -> Shipping Notification

- Setiap worker:
  - ambil pesan
  - lakukan idempotensi (misal `orderId` di DB/Redis)
  - proses task khusus
  - ack/nack pesan

## 3. Alur Data
1. Client `POST /orders` ke publisher
2. Publisher inisialisasi order dengan status `pending`.
3. Publisher publish satu atau beberapa event ke `orders_exchange`:
   - `order.payment` payload order
   - `order.inventory` payload order item
   - `order.shipping` payload shipping mailing
4. RabbitMQ menyalurkan ke queue sesuai routing key.
5. Consumer setiap jenis mengkonsumsi:
   - Payment: verifikasi melalui gateway pembayaran.
   - Inventory: update stok gudang.
   - Shipping: kirim notifikasi ke pelanggan.
6. Worker menulis hasil ke DB/monitoring (status/upstream).

## 4. Desain routing key
- `order.payment` : pesan khusus verifikasi pembayaran.
- `order.inventory` : pesan pembaruan persediaan.
- `order.shipping` : pesan pemberitahuan pengiriman.

Dengan `topic` exchange, mudah menambah jenis task baru (`order.fraud`, `order.packaging`, dll).

## 5. Toleransi dan skalabilitas
- Web nodes auto-scalable karena stateless.
- RabbitMQ tahan beban dengan cluster mode dan persisten messages.
- Consumer dapat dikecil/diperbesar jumlah instance untuk throughput.
- Idempotensi komponen memastikan job duplikat tidak rusak.

## 6. Referensi kode
- Publisher: beradaptasi dari https://github.com/kusnadi8605/notification_publisher untuk `exchange` & `publish`
- Consumer: beradaptasi dari https://github.com/kusnadi8605/notification_consumer untuk `consume` & `ack`.

## 7. Observabilitas dan deployment
- Logging terpusat (ELK/Grafana).
- Metrics di endpoint `/metrics` (Prometheus).
- Deploy: container Docker/GKE/Azure Container Apps.
