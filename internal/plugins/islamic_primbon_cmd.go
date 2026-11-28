package plugins

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func registerIslamicPrimbon(r *bot.Router) {
	r.Register(bot.Command{
		Name: "jadwalsholat", Aliases: []string{"sholat", "jadwalsolat"}, Category: "islamic", Cooldown: 5,
		Description: "Cek jadwal sholat hari ini (.jadwalsholat Jakarta)",
		Handler: func(c *bot.Context) error {
			city := c.Text
			if city == "" {
				city = "Jakarta"
			}
			var res struct {
				Code int `json:"code"`
				Data struct {
					Timings map[string]string `json:"timings"`
					Date    struct {
						Readable string `json:"readable"`
					} `json:"date"`
				} `json:"data"`
			}
			u := fmt.Sprintf("https://api.aladhan.com/v1/timingsByCity?city=%s&country=Indonesia&method=20", url.QueryEscape(city))
			if err := util.HTTPGetJSON(u, &res, nil); err != nil || res.Code != 200 {
				return fmt.Errorf("kota tidak ditemukan")
			}
			t := res.Data.Timings
			txt := fmt.Sprintf(
				"🕌 *JADWAL SHOLAT — %s*\n📅 %s\n━━━━━━━━━━━━━━━━━━━━\n"+
					"• Imsak   : `%s`\n• Subuh   : `%s`\n• Terbit  : `%s`\n• Dzuhur  : `%s`\n• Ashar   : `%s`\n• Maghrib : `%s`\n• Isya    : `%s`",
				strings.ToUpper(city), res.Data.Date.Readable,
				t["Imsak"], t["Fajr"], t["Sunrise"], t["Dhuhr"], t["Asr"], t["Maghrib"], t["Isha"])
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "alquran", Aliases: []string{"surah", "quran"}, Category: "islamic", Cooldown: 5,
		Description: "Baca ayat Al-Quran (.alquran 1 1 = Al-Fatihah ayat 1)",
		Handler: func(c *bot.Context) error {
			if len(c.Args) < 1 {
				_, err := c.Reply("❌ Contoh: `.alquran 1 1` (Surah 1, Ayat 1)")
				return err
			}
			surah, err := strconv.Atoi(c.Args[0])
			if err != nil || surah < 1 || surah > 114 {
				return fmt.Errorf("nomor surah harus 1-114")
			}
			ayat := 1
			if len(c.Args) >= 2 {
				if a, err := strconv.Atoi(c.Args[1]); err == nil && a > 0 {
					ayat = a
				}
			}
			var res struct {
				Data struct {
					NamaLatin string `json:"namaLatin"`
					Arti      string `json:"arti"`
					Ayat      []struct {
						NomorAyat     int    `json:"nomorAyat"`
						TeksArab      string `json:"teksArab"`
						TeksLatin     string `json:"teksLatin"`
						TeksIndonesia string `json:"teksIndonesia"`
					} `json:"ayat"`
				} `json:"data"`
			}
			if err := util.HTTPGetJSON(fmt.Sprintf("https://equran.id/api/v2/surat/%d", surah), &res, nil); err != nil {
				return err
			}
			if ayat > len(res.Data.Ayat) {
				return fmt.Errorf("surah %s hanya memiliki %d ayat", res.Data.NamaLatin, len(res.Data.Ayat))
			}
			a := res.Data.Ayat[ayat-1]
			txt := fmt.Sprintf("📖 *QS. %s (%s) : Ayat %d*\n\n%s\n\n_%s_\n\n*Artinya:*\n\"%s\"",
				res.Data.NamaLatin, res.Data.Arti, a.NomorAyat, a.TeksArab, a.TeksLatin, a.TeksIndonesia)
			_, err = c.Reply(txt)
			return err
		},
	})

	doas := []struct{ title, arab, latin, arti string }{
		{"Doa Sebelum Makan", "اَللّٰهُمَّ بَارِكْ لَنَا فِيْمَا رَزَقْتَنَا وَقِنَا عَذَابَ النَّارِ", "Allahumma baarik lanaa fiimaa razaqtanaa wa qinaa 'adzaaban naar.", "Ya Allah, berkahilah rezeki yang Engkau berikan kepada kami dan peliharalah kami dari siksa api neraka."},
		{"Doa Sebelum Tidur", "بِسْمِكَ اللّٰهُمَّ اَحْيَا وَبِسْمِكَ اَمُوْتُ", "Bismikallahumma ahyaa wa bismika amuut.", "Dengan menyebut nama-Mu ya Allah, aku hidup dan dengan nama-Mu aku mati."},
		{"Doa Keluar Rumah", "بِسْمِ اللّٰهِ تَوَكَّلْتُ عَلَى اللّٰهِ، لَا حَوْلَ وَلَا قُوَّةَ إِلَّا بِاللّٰهِ", "Bismillahi tawakkaltu 'alallah, laa hawla wa laa quwwata illaa billaah.", "Dengan nama Allah aku bertawakal kepada Allah, tiada daya dan kekuatan kecuali dengan pertolongan Allah."},
		{"Doa Kebaikan Dunia Akhirat", "رَبَّنَا آتِنَا فِي الدُّنْيَا حَسَنَةً وَفِي الْآخِرَةِ حَسَنَةً وَقِنَا عَذَابَ النَّارِ", "Rabbanaa aatinaa fid-dunyaa hasanah wa fil-aakhirati hasanah wa qinaa 'adzaaban-naar.", "Ya Tuhan kami, berilah kami kebaikan di dunia dan kebaikan di akhirat serta lindungilah kami dari azab neraka."},
	}
	r.Register(bot.Command{
		Name: "doaharian", Aliases: []string{"doa"}, Category: "islamic", Description: "Tampilkan doa harian acak",
		Handler: func(c *bot.Context) error {
			d := util.PickRandom(doas)
			_, err := c.Reply(fmt.Sprintf("🤲 *%s*\n\n%s\n\n_%s_\n\n*Artinya:* %s", d.title, d.arab, d.latin, d.arti))
			return err
		},
	})

	// Primbon commands
	zodiaks := map[string]string{
		"aries":       "♈ *Aries (21 Mar - 19 Apr)*\nBerani, energik, dan berjiwa pemimpin. Hari ini peluang baru terbuka lebar!",
		"taurus":      "♉ *Taurus (20 Apr - 20 Mei)*\nSetia, sabar, dan pekerja keras. Keuangan terlihat stabil dan menjanjikan.",
		"gemini":      "♊ *Gemini (21 Mei - 20 Jun)*\nCerdas, komunikatif, dan mudah beradaptasi. Waktu tepat untuk memperluas relasi.",
		"cancer":      "♋ *Cancer (21 Jun - 22 Jul)*\nPenyayang, intuitif, dan peduli keluarga. Jaga keseimbangan emosi hari ini.",
		"leo":         "♌ *Leo (23 Jul - 22 Agu)*\nPercaya diri, karismatik, dan dermawan. Pesonamu sedang bersinar terang!",
		"virgo":       "♍ *Virgo (23 Agu - 22 Sep)*\nTeliti, analitis, dan perfeksionis. Fokus pada detail akan membuahkan hasil manis.",
		"libra":       "♎ *Libra (23 Sep - 22 Okt)*\nAdil, harmonis, dan romantis. Keharmonisan dalam hubungan semakin terasa.",
		"scorpio":     "♏ *Scorpio (23 Okt - 21 Nov)*\nMisterius, tekun, dan penuh gairah. Instingmu hari ini sangat tajam.",
		"sagitarius":  "♐ *Sagitarius (22 Nov - 21 Des)*\nOptimis, suka petualangan, dan jujur. Hal tak terduga membawa kebahagiaan.",
		"capricorn":   "♑ *Capricorn (22 Des - 19 Jan)*\nDisiplin, ambisius, dan bertanggung jawab. Kerja kerasmu mulai terlihat hasilnya.",
		"aquarius":    "♒ *Aquarius (20 Jan - 18 Feb)*\nKreatif, independen, dan visioner. Ide unikmu akan diapresiasi banyak orang.",
		"pisces":      "♓ *Pisces (19 Feb - 20 Mar)*\nLembut, imajinatif, dan empatik. Ikuti kata hatimu dalam mengambil keputusan.",
	}
	r.Register(bot.Command{
		Name: "zodiak", Category: "primbon", Description: "Ramalan zodiak (.zodiak leo)",
		Handler: func(c *bot.Context) error {
			z := strings.ToLower(strings.TrimSpace(c.Text))
			if info, ok := zodiaks[z]; ok {
				_, err := c.Reply(info)
				return err
			}
			_, err := c.Reply("❌ Pilih zodiak: aries, taurus, gemini, cancer, leo, virgo, libra, scorpio, sagitarius, capricorn, aquarius, pisces.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "artinama", Category: "primbon", Description: "Cek arti & karakter nama (.artinama Neko)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.artinama Rozzak`")
				return err
			}
			traits := []string{
				"memiliki jiwa kepemimpinan yang kuat, cerdas, dan disenangi banyak orang",
				"berhati lembut, kreatif, dan selalu membawa energi positif di sekitarnya",
				"pekerja keras, pantang menyerah, dan punya keberuntungan dalam karier",
				"penuh karisma, setia kawan, dan bijaksana dalam mengambil keputusan",
			}
			sum := 0
			for _, r := range c.Text {
				sum += int(r)
			}
			_, err := c.Reply(fmt.Sprintf("🔮 *PRIMBON ARTI NAMA*\n\n• Nama: *%s*\n• Karakter: Seseorang bernama *%s* cenderung %s.", c.Text, c.Text, traits[sum%len(traits)]))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "artimimpi", Category: "primbon", Description: "Tafsir arti mimpi (.artimimpi terbang)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.artimimpi melihat naga`")
				return err
			}
			meanings := []string{
				"Pertanda baik! Akan ada kabar menggembirakan atau rezeki tak terduga dalam waktu dekat.",
				"Isyarat agar lebih waspada dan menjaga kesehatan serta ketenangan pikiran.",
				"Melambangkan perubahan positif dan awal babak baru dalam hidupmu.",
				"Menandakan ada seseorang yang sedang merindukan atau memikirkanmu.",
			}
			sum := 0
			for _, r := range c.Text {
				sum += int(r)
			}
			_, err := c.Reply(fmt.Sprintf("🌙 *TAFSIR MIMPI*\n\n• Mimpi: _%s_\n• Makna: %s", c.Text, meanings[sum%len(meanings)]))
			return err
		},
	})
}
