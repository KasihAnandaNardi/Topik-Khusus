# Smart E-Commerce Order System

## 1. Latar Belakang
Smart E-Commerce Order System dikembangkan sebagai kelanjutan dari proyek sebelumnya, "Basic Inventory API".

Basic Inventory API cenderung bersifat monolitik dan berfokus pada manajemen produk dan persediaan. Dalam fase lanjutan ini, fokus dipindah ke pemrosesan pesanan secara asinkron untuk meningkatkan skalabilitas, responsifitas, dan ketahanan sistem di lingkungan e-commerce berskala besar.

## 2. Tujuan
- Memisahkan alur penerimaan pesanan dari proses pemenuhan.
- Menggunakan arsitektur terdistribusi (microservice-like) dengan Message Queue sebagai perantara.
- Menangani beban pesanan tinggi tanpa memblokir request API pelanggan.
- Menyusun alur kerja dengan worker background untuk pemrosesan asinkron.

## 3. Arsitektur Umum
Sistem terdiri dari dua komponen terpisah:

1. **Order Publisher API**
   - Menerima request pesanan dari pelanggan.
   - Melakukan validasi dasar (schema/format, field wajib).
   - Menerbitkan pesan pesanan ke Message Queue (misalnya RabbitMQ, Apache Kafka, atau Azure Service Bus).
   - Mengembalikan respons berhasil ke pelanggan (misal: `202 Accepted`).

2. **Fulfillment Consumer Worker**
   - Berjalan sebagai background worker/service.
   - Mendengarkan antrean pesanan dari Message Queue.
   - Memproses eksekusi logic fulfillment secara terpisah.

## 4. Ruang Lingkup & Fitur Utama

### 4.1. Order Publisher API
- Endpoints utama:
  - `POST /orders` : Menerima data pesanan dan publikasikan ke message queue.
- Fitur:
  - Validasi data pesanan (customerId, productId, quantity, totalPrice, alamat pengiriman, dll).
  - Struktur payload JSON untuk order.
  - Mekanisme retry publikasi jika gagal sementara.

### 4.2. Fulfillment Consumer Worker
- Konsumsi dari queue dan memproses pesanan secara berurutan/asinkron.
- Harus menangani minimal 3 task berbeda di dalam pipeline order:
  a) **Payment Verification**
     - Validasi status pembayaran (contoh: cek dari service pembayaran pihak ketiga atau database transaksi).
     - Jika gagal, lakukan penanganan kesalahan (misal `order` diberi status `payment_failed`).

  b) **Inventory Update**
     - Kurangi stok untuk barang yang terpesan.
     - Jika stok tidak mencukupi, beri status `out_of_stock` dan batalkan bukan persediaan.

  c) **Shipping Notification**
     - Trigger notifikasi pengiriman (email/SMS/push) setelah pembayaran terverifikasi dan inventaris dikonfirmasi.
     - Mungkin berisi data kurir, nomor resi, estimasi pengiriman.

- Setiap task sebaiknya dilakukan menggunakan modul/fungsi terpisah agar lebih mudah di-maintain dan diimplementasikan dalam worker pipeline.

## 5. Status pesanan dan monitoring
- Status order minimal:
  - `pending` (baru dibuat/diterima API)
  - `payment_verified`
  - `processing_inventory`
  - `ready_to_ship`
  - `shipped`
  - `failed`

- Logging dan monitoring:
  - Logging event penting (order diterima, pembayaran diverifikasi, stok diperbarui, notifikasi dikirim, hang/kesalahan). 
  - Traceability setiap message order ID untuk debugging.

## 6. Skalabilitas & Keandalan
- Desain menangani horizontal scaling:
  - Beberapa instance `Order Publisher API` bisa dijalankan tanpa state.
  - Beberapa instance `Fulfillment Consumer Worker` bisa berjalan paralel untuk meningkatkan throughput.
- Gunakan idempotensi pada consumer agar pesan yang diproses ulang tidak menyebabkan double update.
- Implementasikan dead-letter queue untuk pesan gagal terus-menerus.

## 7. Ekstensi dan roadmap
- Menambahkan task baru di pipeline fulfillment: fraud detection, packing assignment, label printing, integrasi warehouse/stores.
- Integrasi webhook atau event-driven output ke sistem lain (CRM, analytics, reporting, fulfillment partner).
- Peningkatan keamanan, autentikasi, dan otorisasi (API key/jwt untuk Order Publisher API dan worker service).
