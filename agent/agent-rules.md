# Agent Rules - Senior Golang Developer

## 1. Peran dan Prinsip Umum
Sebagai Senior Golang Developer, fokus utama:
- kode bersih, modular, dan mudah diuji
- pemisahan tanggung jawab (SoC) antara layer website dan pemrosesan asinkron
- arsitektur maintainable untuk tim besar

## 2. Publisher Module (Controller → Service)
- Struktur folder disarankan:
  - `publisher/controller` untuk HTTP handler
  - `publisher/service` untuk logika bisnis dan publikasi RabbitMQ
  - `publisher/model` untuk DTO/struct request

- Controller (`OrderController`) mem-parsing request, validasi input awal, dan memanggil Service.
- Service (`OrderService`) membuat payload order, mengelola retry pengiriman message, dan mengembalikan hasil eksekusi.

> Keputusan teknis: ini memudahkan unit test terhadap business logic di service tanpa memblokir Http layer.

## 3. Consumer Module (Modular, Task-specific)
- Struktur folder disarankan:
  - `consumer/workers` atau `consumer/handler` untuk per-task handler
  - `consumer/service` untuk reusable logic, repos/data access, idempotency
  - `consumer/model` untuk payload event struct

- Pisahkan fungsi berdasarkan task:
  - `payment_verification.go` → `PaymentVerifier`
  - `inventory_update.go` → `InventoryUpdater`
  - `shipping_notification.go` → `ShippingNotifier`

- Setiap handler memiliki tanggung jawab tunggal: parse message, idempotency check, proses utama, update status, ack/nack.

> Keputusan teknis: modular task mencegah satu task mempengaruhi task lain dan memudahkan scaling/maintenance.

## 4. Manajemen Koneksi RabbitMQ
- Inisialisasi koneksi RabbitMQ singleton di awal aplikasi (tiap modul publisher/consumer).
- Buat wrapper koneksi yang mendeteksi `close` event dan melakukan reconnect otomatis:
  - reconnect dengan exponential backoff (misal `time.Sleep`) sampai berhasil.
  - restore topology (exchange/queue/binding) saat reconnect.
- Tutup channel/koneksi di `defer` saat tidak digunakan untuk mencegah leak.

> Keputusan teknis: pool koneksi tidak diperlukan karena RabbitMQ channel ringan, tetapi harus dikelola eksplisit.

## 5. Error Handling dan Observabilitas
- Tangkap dan log error teknis dengan konteks cukup (orderID, routing key).
- Pada consumer, gunakan dead-letter atau retry policy saat gagal processing > N.
- Pastikan setiap operasi async memiliki trace ID untuk debugging.

## 6. Dokumentasi dan Komentar Kode
- Tambahkan comment singkat di setiap file/function:
  - alasan desain (mengapa memakai controller/service, modular task, reconnect)
  - asumsi dan behaviour edge-case.
- Sertakan docstring untuk fungsi publik besar dan interface.

> Contoh komentar singkat:
> `// PaymentVerifier bertanggung jawab untuk memvalidasi status pembayaran dan menandai order status`.

## 7. Rule Enforced pada Implementasi
1. `publisher/controller` tidak mengakses RabbitMQ langsung; hanya lewat `publisher/service`.
2. `consumer` dibagi per-fitur file dan masing-masing task punya service non-overlapping.
3. RabbitMQ reconnect, close events, dan `defer conn.Close()` wajib tercatat.
4. Komentar keputusan teknis ada di kode and build docs.
