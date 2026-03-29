# Workflow: Implement RabbitMQ Integration

## 1. Definisi Exchange & Routing
- Exchange utama: `ecommerce_exchange` (tipe `topic`).
- Routing keys:
  - `order.payment`
  - `order.inventory`
  - `order.shipping`

- Queue bindings:
  - `payment_queue` bind ke `order.payment`
  - `inventory_queue` bind ke `order.inventory`
  - `shipping_queue` bind ke `order.shipping`

## 2. Publisher
1. Buat package `publisher`.
2. Buat central publish function:
   - `PublishOrderTask(ctx, taskType, orderPayload)`
   - taskType bisa `payment`, `inventory`, `shipping`.
3. Map taskType ke routing key:
   - `payment` -> `order.payment`
   - `inventory` -> `order.inventory`
   - `shipping` -> `order.shipping`
4. Serialize `orderPayload` ke JSON.
5. Publish ke `ecommerce_exchange` dengan routing key.
6. Tanggapan: success atau error.

## 3. Consumer
1. Buat package `consumer` dengan daemon worker.
2. Worker membuat connection/channel ke RabbitMQ, register queue:
   - `payment_queue`, `inventory_queue`, `shipping_queue`.
3. Start consumer loop pada setiap queue.
4. Saat pesan diterima, tentukan router berdasarkan `routingKey`.
5. Gunakan switch-case atau map router:
   - `order.payment` -> `HandlePayment(msg)`
   - `order.inventory` -> `HandleInventory(msg)`
   - `order.shipping` -> `HandleShipping(msg)`
6. Handler membuat pekerjaan sesuai logika:
   - parse payload, verifikasi, update status, ack/nack.

## 4. Dampak dan best practice
- Gunakan `prefetch` untuk mengatur jumlah task concurrent.
- Gunakan idempotency key.
- Pastikan reconnect otomatis saat koneksi drop.
- Log event dan error processing per routing key.
