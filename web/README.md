# INDICO OTT Frontend (Web)

Ringkas: frontend ini adalah aplikasi React + Vite yang memanggil backend di `/api`.

## Jalankan development

1. Masuk ke folder `web`
2. Install dependency:
   ```bash
   cd web
   npm install
   ```
3. Jalankan dev server:
   ```bash
   npm run dev
   ```
4. Buka browser ke URL yang ditampilkan, biasanya `http://localhost:5173`

## Catatan

- Vite sudah dikonfigurasi untuk proxy ke backend di `http://localhost:8080`.
- Pastikan backend API `subscription-api` berjalan di `http://localhost:8080` sebelum menggunakan fitur subscribe / activate.
- Token aktivasi akan disimpan di `localStorage` dan halaman akan berpindah otomatis ke mode aktivasi/status.
