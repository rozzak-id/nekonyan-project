# Nekonyan Project

Bot WhatsApp Multi-Device berbasis bahasa pemrograman **Go** yang menggunakan pustaka **github.com/polymorfa/hypermeow** sebagai pengganti Baileys, dipadukan dengan penyimpanan sesi **SQLite Pure-Go** dari `modernc.org/sqlite` sehingga dapat berjalan ringan tanpa memerlukan kompilator C atau CGO.

---

## Arsitektur dan Keunggulan Teknis

1. **Engine HyperMeow Berbasis Go**
   Menggunakan implementasi protokol WhatsApp Multi-Device asli di Go yang hemat memori, stabil untuk koneksi jangka panjang, mendukung identitas LID-first, Native Flow interaktif, serta manajemen Saluran WhatsApp secara native.
2. **SQLite Pure-Go Tanpa CGO**
   Sesi WhatsApp disimpan di `session/nekonyan.db` dengan mode WAL menggunakan driver `modernc.org/sqlite`. Aplikasi dapat dikompilasi dan dijalankan langsung di Windows, Linux, macOS, maupun Termux tanpa instalasi `gcc`.
3. **Sistem Menu Interaktif Location Thumbnail**
   Seluruh katalog menu menggunakan `MenuButton` builder berbasis `InteractiveMessage` dengan header `LocationMessage` berthumbnail JPEG baseline 170x96 piksel, tombol kombinasi `single_select` dan `quick_reply` pada jalur `native_flow` mode `mixed`, serta catatan kaki `© Nekonyan Project`.
4. **Filter Anti-Spam Offline Sync**
   Saat bot dinyalakan ulang setelah sempat mati, `OfflineSyncPreview`, `OfflineSyncCompleted`, dan pengecekan timestamp otomatis menyaring pesan lama yang menumpuk agar bot tidak membalas secara massal.
5. **Database Lokal Thread-Safe**
   Data pengguna, grup, clan, energi, koin, bank, RPG, catatan pribadi, serta statistik penggunaan disimpan otomatis secara berkala ke `database/store.json`.

---

## Struktur Proyek

```text
nekonyan-project/
├── main.go                       # Titik masuk aplikasi, pemuatan config, DB, dan HyperMeow
├── config.json                   # Konfigurasi utama bot, owner, login, fitur, dan pesan
├── go.mod                        # Daftar modul dan dependensi Go
├── assets/
│   └── nekonyan_banner_thumb.jpg # Gambar thumbnail banner 170x96 JPEG baseline
├── data/
│   ├── kamus.json                # Data referensi kamus
│   └── quizbattle.json           # Data referensi kuis
└── internal/
    ├── config/                   # Loader dan penyimpanan config.json
    ├── database/                 # Manajemen data user, grup, clan, dan statistik
    ├── media/                    # Pengolah FFmpeg untuk stiker WebP EXIF dan efek audio
    ├── util/                     # Helper HTTP, format angka, durasi, dan Levenshtein
    ├── bot/
    │   ├── client.go             # Koneksi HyperMeow, login QR/Pairing, filter offline sync
    │   ├── context.go            # Abstraksi pesan, pengiriman media, dan parser klik tombol
    │   ├── menu_button.go        # Builder kartu tombol interaktif Location Thumbnail
    │   ├── router.go             # Router command, middleware izin, cooldown, dan energi
    │   └── protection.go         # Proteksi grup otomatis, AFK, welcome, dan autoreply
    └── plugins/                  # Seluruh modul fitur dan command bot
```

---

## Persyaratan Sistem

- **Go** versi **1.26** atau lebih baru
- **FFmpeg** opsional namun wajib terpasang jika ingin menggunakan fitur pembuatan stiker, konversi media, dan efek audio
- Koneksi internet stabil untuk komunikasi WebSocket WhatsApp serta pemanggilan API publik

---

## Panduan Konfigurasi Awal

Sebelum menjalankan bot, buka dan sesuaikan file `config.json`:

- **`bot.name`**: Nama bot yang tampil di header menu dan footer
- **`bot.prefix`**: Awalan command, bawaan `.`
- **`bot.mode`**: `public` untuk semua pengguna atau `self` khusus owner
- **`owner.name`**: Nama pemilik bot
- **`owner.numbers`**: Daftar nomor WhatsApp owner dengan format internasional tanpa tanda plus, contoh `62895385963163`
- **`session.use_pairing_code`**:
  - Isi `false` untuk login menggunakan **QR Code** di terminal
  - Isi `true` untuk login menggunakan **Pairing Code**, lalu isi `session.pairing_number` dengan nomor WhatsApp bot
- **`features.auto_read`**: `true` untuk otomatis membaca semua pesan masuk, bisa diubah langsung lewat chat dengan `.read on` atau `.read off`
- **`features.auto_typing`**: `true` untuk menampilkan status sedang mengetik saat memproses command
- **`features.anti_call`**: `true` untuk otomatis menolak panggilan masuk
- **`api_keys.gemini`**: Opsional, isi API key Google Gemini jika ingin memakai kuota resmi

### Mengganti Gambar Thumbnail Menu

Agar gambar thumbnail tampil sempurna di WhatsApp Android, ganti file `assets/nekonyan_banner_thumb.jpg` dengan gambar berformat JPEG baseline berukuran tepat **170x96 piksel** menggunakan FFmpeg:

```bash
ffmpeg -y -i gambar_asli.jpg -vf "scale=170:96:force_original_aspect_ratio=increase,crop=170:96" -pix_fmt yuvj420p -q:v 10 assets/nekonyan_banner_thumb.jpg
```

---

## Cara Pemasangan dan Menjalankan

### 1. Windows

1. Pastikan Go dan FFmpeg sudah terpasang di sistem.
2. Clone repository dan masuk ke direktori proyek:
   ```powershell
   git clone https://github.com/rozzak-id/nekonyan-project.git
   cd nekonyan-project
   ```
3. Unduh dependensi dan build aplikasi:
   ```powershell
   go mod tidy
   go build -o nekonyan.exe .
   ```
4. Jalankan bot:
   ```powershell
   .\nekonyan.exe
   ```
5. Scan QR Code atau masukkan Pairing Code yang muncul di terminal pada aplikasi WhatsApp di ponsel kamu.

### 2. Linux VPS - Ubuntu atau Debian

1. Pasang Go dan FFmpeg:
   ```bash
   sudo apt update && sudo apt install -y git ffmpeg
   ```
   Pasang Go versi terbaru dari situs resmi golang.org atau gunakan binary hasil cross-compile dari Windows:
   ```powershell
   $env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
   go build -o nekonyan-linux-amd64 .
   ```
2. Jika build langsung di VPS:
   ```bash
   git clone https://github.com/rozzak-id/nekonyan-project.git
   cd nekonyan-project
   go build -o nekonyan .
   chmod +x nekonyan
   ./nekonyan
   ```
3. Untuk menjalankan di latar belakang agar tetap hidup setelah SSH ditutup, gunakan `tmux` atau `screen`:
   ```bash
   tmux new -s nekonyan
   ./nekonyan
   ```

### 3. macOS - Apple Silicon dan Intel

1. Pasang Go dan FFmpeg lewat Homebrew:
   ```bash
   brew install go ffmpeg git
   ```
2. Clone, build, dan jalankan:
   ```bash
   git clone https://github.com/rozzak-id/nekonyan-project.git
   cd nekonyan-project
   go build -o nekonyan .
   ./nekonyan
   ```

### 4. Termux - Android

Kompilasi langsung di dalam Termux disarankan agar resolver DNS Android berjalan normal:

```bash
pkg update && pkg upgrade -y
pkg install git golang ffmpeg -y
git clone https://github.com/rozzak-id/nekonyan-project.git
cd nekonyan-project
go build -o nekonyan .
termux-wake-lock
./nekonyan
```

---

## Penjelasan Lengkap Fitur dan Daftar Command

Seluruh command menggunakan prefix yang diatur di `config.json`, bawaan `.`.

### 1. Menu Utama dan Navigasi
- `.menu` / `.help` / `.start` : Menampilkan kartu katalog menu interaktif dengan tombol daftar kategori
- `.allmenu` : Menampilkan seluruh daftar command dalam satu kartu
- `.carifitur` : Mencari command berdasarkan kata kunci
- `.button` / `.btn` / `.tombol` : Contoh kartu tombol interaktif dengan Location Thumbnail
- `.ping` / `.speed` : Mengukur kecepatan respon, penggunaan RAM, jumlah goroutine, dan uptime
- `.runtime` / `.uptime` : Menampilkan durasi bot aktif
- `.owner` : Menampilkan informasi kontak pemilik bot
- `.donasi` : Menampilkan informasi donasi dari konfigurasi
- `.rules` : Menampilkan peraturan penggunaan bot
- `.totalfitur` / `.botinfo` : Statistik jumlah command, pengguna, grup, clan, dan total hit
- `.sc` : Informasi versi Go dan pustaka yang digunakan
- `.listprem` : Daftar pengguna berstatus premium

### 2. Informasi Publik
- `.gempa` : Data gempa bumi terbaru lengkap dengan peta guncangan dari BMKG
- `.cuaca` : Prakiraan cuaca real-time berdasarkan nama kota
- `.wikipedia` / `.wiki` : Ringkasan artikel Wikipedia Bahasa Indonesia
- `.ipinfo` : Pelacakan lokasi, ISP, dan koordinat dari alamat IP
- `.waktu` : Jam aktif zona WIB, WITA, WIT, dan UTC
- `.kurs` : Nilai tukar mata uang asing terhadap Rupiah

### 3. Pengguna dan Ekonomi
- `.profile` / `.me` / `.limit` : Menampilkan profil, level, EXP, energi, koin, bank, dan clan
- `.daftar` : Mendaftar sebagai anggota dengan format `.daftar nama.umur`
- `.unreg` : Menghapus status pendaftaran
- `.ceksn` : Menampilkan nomor seri unik akun pengguna
- `.setbirthday` dan `.birthdaylist` : Menyimpan dan melihat daftar ulang tahun
- `.daily`, `.weekly`, `.monthly` : Klaim bonus koin, energi, dan EXP berkala
- `.leaderboard` / `.topkoin` : Peringkat 10 pengguna dengan total koin terbanyak
- `.toplevel` / `.rank` : Peringkat 10 pengguna dengan level tertinggi
- `.transfer` : Mengirim koin ke pengguna lain
- `.buyenergi` : Membeli energi tambahan menggunakan koin

### 4. Manajemen Owner
- `.self` dan `.public` : Mengganti mode akses bot antara khusus owner dan publik
- `.read on` / `.read off` : Mengaktifkan atau mematikan auto-read pesan masuk
- `.autotyping` dan `.anticall` : Mengatur status mengetik otomatis dan tolak panggilan otomatis
- `.setprefix`, `.setbotname`, `.setbio` : Mengubah prefix, nama bot, dan bio WhatsApp bot
- `.addowner`, `.delowner`, `.listowner` : Mengelola daftar owner tambahan
- `.addprem`, `.delprem` : Memberikan atau mencabut status premium dengan masa aktif harian
- `.ban`, `.unban`, `.listban` : Memblokir atau membuka akses pengguna pada bot
- `.addkoin`, `.addenergi`, `.resetlimit` : Mengatur saldo koin dan energi pengguna
- `.bcgc` : Mengirim siaran pengumuman ke semua grup
- `.join` dan `.leave` : Memasukkan bot ke grup lewat tautan atau keluar dari grup
- `.block` dan `.unblock` : Memblokir atau membuka blokir nomor pada akun WhatsApp bot
- `.backup` : Menyimpan database ke disk secara manual
- `.exec` : Menjalankan perintah shell langsung dari WhatsApp khusus owner

### 5. Manajemen Grup dan Proteksi Otomatis
- **Pengaturan**: `.group open`, `.group close`, `.setnamegc`, `.setdesc`, `.linkgc`, `.revoke`, `.infogc`, `.listadmin`, `.banchat`
- **Moderasi**: `.add`, `.kick`, `.promote`, `.demote`, `.warn`, `.unwarn`, `.mute`, `.unmute`, `.del`
- **Meta AI Grup**: `.addmeta` / `.addai` dan `.delmeta` / `.delai` untuk menambahkan atau mengeluarkan Meta AI dari grup
- **Sambutan**: `.welcome`, `.goodbye`, `.setwelcome`, `.setgoodbye`
- **Proteksi Otomatis**: `.antilink`, `.antilinkgc`, `.antilinkkick`, `.antitoxic`, `.antispam`, `.antisticker`, `.antimedia`, `.antidocument`, `.antivirtex`, `.antiviewonce`, `.autosticker`
- **Interaksi Grup**: `.tagall`, `.hidetag`, `.afk`, `.mulaiabsen`, `.absen`, `.cekabsen`, `.hapusabsen`, `.addautoreply`, `.delautoreply`, `.listautoreply`

### 6. Stiker, Maker, dan Konversi Audio
- **Stiker**: `.s` / `.sticker` dari gambar atau video, `.swm` / `.take` untuk ganti watermark EXIF, `.toimg` dari stiker ke PNG, `.brat`, `.qc`, `.smeme`
- **Konversi dan Efek Audio FFmpeg**: `.tomp3`, `.tovn` / `.toptt`, `.bass`, `.blown`, `.deep`, `.earrape`, `.fast`, `.fat`, `.nightcore`, `.reverse`, `.robot`, `.slow`, `.squirrel`
- **Encoding dan Tautan**: `.shorturl`, `.qr`, `.base64`, `.hex`, `.binary`

### 7. Tools dan Utilitas
- `.translate` / `.tr` : Terjemahan teks multi-bahasa
- `.tts` : Konversi teks menjadi suara
- `.ssweb` : Tangkapan layar halaman situs web
- `.rvo` : Membuka media ViewOnce yang dibalas
- `.getpp` : Mengambil foto profil target
- `.calc` : Kalkulator cepat
- `.hash`, `.uuid`, `.password`, `.dns`, `.fetch`, `.jsonfmt` : Utilitas pengembang
- `.cekoperator` : Deteksi operator seluler Indonesia dari nomor HP
- `.addnote`, `.listnote`, `.delnote` : Catatan pribadi per pengguna

### 8. AI, Downloader, Pencarian, dan Stalker
- **AI**: `.ai`, `.gpt4o`, `.gemini`, `.qwen`, `.muslimai`, `.matematika`, `.quillbot`, `.simi`, `.txt2img`
- **Downloader**: `.tiktok`, `.ttmp3`, `.instagram`, `.ytmp3`, `.ytmp4`, `.githubdl`
- **Pencarian**: `.github`, `.npm`, `.lirik`, `.itunes`
- **Stalker**: `.ghstalk`, `.npmstalk`

### 9. Hiburan, Cek, Menfess, Roleplay, Islamic, Primbon, dan Anime
- **Fun**: `.apakah`, `.kapankah`, `.bisakah`, `.haruskah`, `.bagaimana`, `.berapa`, `.dimana`, `.siapa`, `.mengapa`, `.akankah`, `.rate`, `.cekkhodam`, `.soulmatch`, `.truth`, `.dare`, `.tod`, `.bucin`, `.quotes`, `.jokes`, `.fakta`, serta sistem pasangan `.tembak`, `.terima`, `.tolak`, `.putus`
- **Cek**: Tersedia 48 command pengecekan lengkap seperti `.cekcantik`, `.cekganteng`, `.cekbucin`, `.cekwibu`, `.cekgacha`, `.cekjodoh`, `.cekhoki`, `.cekowner`, `.cekprem`, `.cekpartner`, dan lainnya
- **Menfess Anonim**: `.menfess`, `.balas`, `.cekmenfess`, `.tolakmenfess`, `.tarikmenfess`, `.ungkapmenfess`, `.samaranmenfess`, `.blokmenfess`
- **Roleplay**: `.bite`, `.bonk`, `.cuddle`, `.bully`, `.highfive`, `.handhold`, `.glomp`, `.lick`, `.yeet`, `.kill`, `.rpmood`, `.rpprofile`
- **Islamic dan Primbon**: `.jadwalsholat`, `.alquran`, `.doaharian`, `.zodiak`, `.artinama`, `.artimimpi`
- **Anime dan Random**: `.waifu`, `.neko`, `.shinobu`, `.megumin`, `.hug`, `.kiss`, `.pat`, `.slap`, `.wink`, `.poke`, `.dance`, `.topanime`, `.anime`, `.kucing`, `.anjing`, `.meme`

### 10. Game Interaktif, RPG, dan Clan
- **Game**: `.tebakkata`, `.caklontong`, `.asahotak`, `.susunkata`, `.tebakbendera`, `.tebakemoji`, `.tebakkimia`, `.tebakkalimat`, `.math`, `.blackjack`, `.slot`, `.suit`, `.tebakangka`, `.hint`, `.nyerah`
- **RPG**: `.rpg`, `.tas`, `.adventure`, `.hunt`, `.mining`, `.fishing`, `.work`, `.heal`, `.shop`, `.buy`, `.sell`, `.deposit`, `.withdraw`, `.rob`
- **Clan**: `.clancreate`, `.claninfo`, `.clanjoin`, `.clanleave`, `.clanwar`, `.clanleaderboard`

### 11. Saluran WhatsApp, JPM, PushKontak, dan Vercel
- **Saluran WhatsApp**: `.chinfo` / `.idch`, `.chfollow`, `.chunfollow`, `.chmute`, `.chunmute`, `.chcreate`, `.chpost`
- **JPM dan PushKontak**: `.jpm`, `.jpmht`, `.jpmstatus`, `.blacklistjpm`, `.pushkontak`, `.savekontak`, `.setjeda`, `.stoppush`
- **Vercel Manager**: `.setvercel`, `.vlist`, `.vinfo`, `.vdeployments`, `.vdomain`, `.vdelete`

---

© Nekonyan Project
