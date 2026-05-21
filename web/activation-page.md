Buat halaman React mobile-first dengan style modern minimalis seperti halaman detail subscription streaming app. Tema dominan hitam, putih, abu terang, dan merah khas Netflix/Netplay.

## Layout Umum

- Fullscreen mobile layout (`100vh`)
- Background body: `#F3F3F3`
- Scroll vertical
- Safe area iPhone style
- Font: `SF Pro Display` atau fallback `Inter, sans-serif`
- Tampilan clean, premium, modern

---

# Struktur Halaman

## 1. Header Hero Section

### Container

- Tinggi sekitar `330px`
- Background hitam gelap gradient:
  - `linear-gradient(to bottom, #120909, #0A0505)`

- Border radius bawah:
  - `border-bottom-left-radius: 8px`
  - `border-bottom-right-radius: 8px`

- Shadow halus bawah

### Back Button

- Posisi:
  - top: `48px`
  - left: `24px`

- Icon:
  - chevron left putih

- Ukuran:
  - `24px`

- Opacity sedikit redup (`0.9`)

### Status Bar Dummy

- Simulasi iPhone status bar:
  - jam kiri atas "9:41"
  - signal, wifi, battery kanan atas

- Warna putih

### Logo Tengah

- Posisi center horizontal & vertical
- Teks besar merah:
  - "NETPLAY"

- Font:
  - bold condensed cinematic style

- Warna:
  - `#E50914`

- Efek:
  - drop shadow hitam

- Di bawah logo:
  - teks putih kecil "ORIGINALS"
  - letter spacing besar (`0.25em`)

---

# 2. Content Section

### Container

- Background:
  - `#F3F3F3`

- Padding horizontal:
  - `24px`

- Margin top:
  - `32px`

---

## 3. Title

### Text:

`Indico x Netplay`

### Style

- Font size:
  - `42px`

- Font weight:
  - `800`

- Warna:
  - `#000000`

- Margin bottom:
  - `32px`

---

# 4. Warning / Notice Text

### Text

```
Benefit Netplay Anda hanya dapat digunakan setelah langganan Netplay di luar Indico Anda dihentikan.
```

### Style

- Font size:
  - `28px`

- Font weight:
  - `800`

- Line height:
  - `1.2`

- Warna merah:
  - `#D80C18`

- Margin bottom:
  - `28px`

---

# 5. Section "Syarat & Ketentuan"

### Heading

- Font size:
  - `24px`

- Font weight:
  - `800`

- Warna hitam

### Ordered List

Gunakan numbered list.

### Style List

- Font size:
  - `18px`

- Line height:
  - `1.5`

- Warna:
  - `#44484F`

- Spacing antar item:
  - `12px`

### Isi

1. Pelanggan otomatis berlangganan NETPLAY PREMIUM BULANAN selama 24 bulan terhitung sejak pembelian paket Netplay Premium Indico x Netplay.
2. Pelanggan otomatis berlangganan NETPLAY PREMIUM BULANAN selama 24 bulan terhitung sejak berlangganan paket Netplay Premium.
3. Pelanggan dapat berhenti kapan saja dengan mengakses: netplay.com/account, kemudian pilih “Kelola Langganan” untuk selanjutnya pilih “Batalkan langganan”.

---

# 6. Divider Indicator

### Bentuk

- Rounded pill kecil horizontal
- Ukuran:
  - width `48px`
  - height `8px`

- Warna:
  - `#D8D8DD`

- Posisi center
- Margin vertical:
  - `32px`

---

# 7. Section "PEMBERITAHUAN"

### Heading

- Uppercase
- Font size:
  - `22px`

- Font weight:
  - `800`

- Text align center
- Warna:
  - `#20232A`

---

## Notification Box

### Layout

- Flex row
- Text kiri
- Checkbox kanan bawah

### Text

```
Dengan membeli paket ini, Anda menyetujui untuk berlangganan Netplay Premium sesuai dengan syarat dan ketentuan yang berlaku.
```

### Style

- Font size:
  - `17px`

- Line height:
  - `1.4`

- Warna abu:
  - `#7C8394`

### Checkbox

- Ukuran:
  - `34px`

- Border:
  - `3px solid #707070`

- Border radius:
  - `4px`

- Background putih

---

# 8. Bottom Sticky CTA

## Container

- Posisi fixed bottom
- Width full
- Background putih semi transparan
- Padding:
  - `16px 24px 28px`

- Shadow atas lembut

---

## Button "Aktivasi Sekarang"

### State Disabled

Karena checkbox belum dicentang.

### Style

- Width full
- Height:
  - `64px`

- Border radius:
  - `999px`

- Background:
  - `#D2D2D2`

- Text color:
  - `#FFFFFF`

- Font size:
  - `22px`

- Font weight:
  - `700`

### State Enabled

Jika checkbox dicentang:

- Background berubah merah:
  - `#D80C18`

- Shadow merah halus
- Active press animation scale kecil

---

# Behaviour

## Checkbox Logic

- Checkbox toggle boolean state
- Button disabled jika unchecked
- Button enabled jika checked

---

# Style Direction

Gunakan aesthetic:

- Netflix inspired
- Premium OTT subscription page
- Minimalis modern
- Clean spacing
- Typography besar dan tegas
- Mobile-first
- Sedikit iOS native feel

---

# Technical Requirements

- React + TypeScript
- Tailwind CSS
- Gunakan `flex` dan `gap`
- Sticky bottom CTA
- Responsive mobile width
- Gunakan state React untuk checkbox interaction
- Hindari scrollbar horizontal
- Gunakan semantic HTML
