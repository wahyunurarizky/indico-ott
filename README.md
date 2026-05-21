# INDICO OTT

## Jalankan API dan Web (development)

1. Pastikan backend berjalan:
   ```bash
   cd subscription-api
   go run ./cmd/api/main.go
   ```

2. Buka tab baru lalu jalankan frontend:
   ```bash
   cd web
   npm install
   npm run dev
   ```

3. Akses frontend di browser pada URL yang ditampilkan oleh Vite.

> Backend harus berjalan di `http://localhost:8080` agar frontend dapat memanggil `/api` tanpa masalah.
