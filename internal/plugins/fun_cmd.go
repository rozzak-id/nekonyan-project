package plugins

import (
	"fmt"
	"math/rand"
	"strings"
	"sync"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

var (
	proposalMu sync.Mutex
	proposals  = map[string]string{} // targetJID -> proposerJID
)

func registerFun(r *bot.Router) {
	// Magic 8-ball style questions
	qa := map[string][]string{
		"apakah":    {"Iya, pasti!", "Tentu saja!", "Bisa jadi...", "Mungkin tidak.", "Tidak sama sekali!", "Coba tanya lagi nanti."},
		"kapankah":  {"Besok!", "Minggu depan.", "Bulan depan!", "Tahun depan mungkin...", "Sebentar lagi!", "Entahlah, sabar ya~"},
		"bisakah":   {"Bisa banget!", "Pasti bisa kalau usaha!", "Agak susah sih.", "Tidak bisa kayaknya.", "Mungkin bisa!"},
		"haruskah":  {"Harus banget!", "Sebaiknya iya.", "Terserah kamu aja.", "Jangan deh.", "Pikirkan matang-matang dulu."},
		"bagaimana": {"Dengan usaha dan doa!", "Pelan-pelan tapi pasti.", "Ikuti kata hatimu.", "Minta bantuan teman!"},
		"berapa":    {"100%", "77", "42", "999+", "10 aja cukup", "0 wkwk"},
		"dimana":    {"Di hatimu~", "Di dekat sini!", "Jauh di seberang sana.", "Di tempat yang tak terduga."},
		"siapa":     {"Kamu sendiri!", "Orang di sebelahmu.", "Seseorang yang diam-diam memperhatikanmu.", "Rahasia dong~"},
		"mengapa":   {"Karena sudah takdir!", "Karena kamu keren.", "Biar hidup lebih berwarna.", "Entahlah, misteri ilahi."},
		"akankah":   {"Akan terjadi!", "Kemungkinan besar iya!", "50:50 nih.", "Sepertinya belum."},
	}
	for cmd, answers := range qa {
		name, ans := cmd, answers
		r.Register(bot.Command{
			Name: name, Category: "fun", Cooldown: 2,
			Description: "Tanya bot dengan '" + name + " ...'",
			Handler: func(c *bot.Context) error {
				if c.Text == "" {
					_, err := c.Reply(fmt.Sprintf("❌ Contoh: `.%s aku bakal sukses?`", name))
					return err
				}
				_, err := c.Reply(fmt.Sprintf("🔮 *Pertanyaan:* %s %s\n💬 *Jawaban:* %s", name, c.Text, util.PickRandom(ans)))
				return err
			},
		})
	}

	r.Register(bot.Command{
		Name: "rate", Category: "fun", Description: "Beri rating 0-100 untuk sesuatu",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.rate ketampananku`")
				return err
			}
			_, err := c.Reply(fmt.Sprintf("⭐ *RATE:* %s\n📊 Skor: *%d / 100*", c.Text, rand.Intn(101)))
			return err
		},
	})

	khodams := []string{
		"Macan Putih", "Naga Emas", "Kucing Oren", "Harimau Sumatera", "Garuda Sakti",
		"Rawa Rontek", "Kulkas 2 Pintu", "Rice Cooker Cosmos", "Tuyul Mohawk", "Kuntilanak Glowing",
		"Biawak Terbang", "Kura-kura Ninja", "Capybara Santuy", "Singa Api", "Rubah Ekor Sembilan",
		"Sapu Lidi Sakti", "Gajah Terbang", "Elang Hitam", "Ular Naga", "Hiu Darat",
	}
	r.Register(bot.Command{
		Name: "cekkhodam", Aliases: []string{"khodam"}, Category: "fun", Cooldown: 3,
		Description: "Cek khodam pendamping kamu",
		Handler: func(c *bot.Context) error {
			name := c.Text
			if name == "" {
				name = c.PushName
			}
			_, err := c.Reply(fmt.Sprintf("👻 *CEK KHODAM*\n\n• Nama: *%s*\n• Khodam: *%s* ✨", name, util.PickRandom(khodams)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "soulmatch", Aliases: []string{"jodoh"}, Category: "fun", Cooldown: 3,
		Description: "Cek kecocokan dua nama (.soulmatch Andi|Budi)",
		Handler: func(c *bot.Context) error {
			parts := strings.SplitN(c.Text, "|", 2)
			if len(parts) < 2 {
				_, err := c.Reply("❌ Contoh: `.soulmatch Neko|Nyan`")
				return err
			}
			pct := rand.Intn(101)
			bar := strings.Repeat("❤️", pct/20) + strings.Repeat("🖤", 5-pct/20)
			_, err := c.Reply(fmt.Sprintf("💘 *SOULMATCH*\n\n%s ❤️ %s\nKecocokan: *%d%%*\n%s",
				strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), pct, bar))
			return err
		},
	})

	truths := []string{
		"Siapa crush terakhirmu?", "Apa rahasia terbesar yang belum pernah kamu ceritakan?",
		"Pernah bohong sama orang tua? Tentang apa?", "Hal paling memalukan yang pernah kamu alami?",
		"Siapa orang yang paling sering kamu stalk?", "Pernah ghosting orang?",
	}
	dares := []string{
		"Kirim VN nyanyi lagu favoritmu selama 10 detik!", "Ganti bio WA jadi 'Aku wibu sejati' selama 1 jam!",
		"Chat orang terakhir di daftar chatmu bilang 'Aku kangen'!", "Kirim foto random dari galeri sekarang!",
		"Ketik kalimat pujian untuk 3 orang di grup ini!",
	}
	r.Register(bot.Command{Name: "truth", Category: "fun", Description: "Pertanyaan Truth (Truth or Dare)", Handler: func(c *bot.Context) error {
		_, err := c.Reply("🎯 *TRUTH:*\n> " + util.PickRandom(truths))
		return err
	}})
	r.Register(bot.Command{Name: "dare", Category: "fun", Description: "Tantangan Dare (Truth or Dare)", Handler: func(c *bot.Context) error {
		_, err := c.Reply("🔥 *DARE:*\n> " + util.PickRandom(dares))
		return err
	}})
	r.Register(bot.Command{Name: "tod", Category: "fun", Description: "Acak Truth atau Dare", Handler: func(c *bot.Context) error {
		if rand.Intn(2) == 0 {
			_, err := c.Reply("🎯 *TRUTH:*\n> " + util.PickRandom(truths))
			return err
		}
		_, err := c.Reply("🔥 *DARE:*\n> " + util.PickRandom(dares))
		return err
	}})

	bucins := []string{
		"Aku gak butuh peta, soalnya semua arah hidupku selalu menuju ke kamu.",
		"Kalau mencintaimu adalah kesalahan, biarlah aku salah selamanya.",
		"Kamu itu kayak WiFi, bikin aku selalu pengen connect terus.",
		"Senyummu itu lebih manis dari gula aren di es kopi susu.",
	}
	quotes := []string{
		"Kesuksesan dimulai dari keberanian untuk mencoba.",
		"Jangan bandingkan prosesmu dengan hasil orang lain.",
		"Hari ini mungkin berat, tapi besok kamu akan bersyukur tidak menyerah.",
		"Kegagalan adalah guru terbaik menuju keberhasilan.",
	}
	jokes := []string{
		"Kenapa programmer suka gelap? Karena light attracts bugs!",
		"Ikan apa yang suka berhenti? Ikan pause.",
		"Sayur apa yang pintar nyanyi? Kol-play.",
		"Kenapa komputer masuk angin? Karena kebanyakan buka Windows.",
	}
	fakta := []string{
		"Madu adalah satu-satunya makanan yang tidak pernah basi.",
		"Gurita memiliki 3 jantung dan darah berwarna biru.",
		"Sidik jari koala sangat mirip dengan sidik jari manusia.",
		"Satu hari di Venus lebih lama daripada satu tahun di Venus.",
	}
	r.Register(bot.Command{Name: "bucin", Aliases: []string{"gombal"}, Category: "fun", Description: "Kata-kata bucin/gombal acak", Handler: func(c *bot.Context) error {
		_, err := c.Reply("💘 " + util.PickRandom(bucins))
		return err
	}})
	r.Register(bot.Command{Name: "quotes", Aliases: []string{"motivasi", "bijak", "senja", "renungan"}, Category: "fun", Description: "Quotes bijak & motivasi acak", Handler: func(c *bot.Context) error {
		_, err := c.Reply("✨ _\"" + util.PickRandom(quotes) + "\"_")
		return err
	}})
	r.Register(bot.Command{Name: "jokes", Aliases: []string{"receh", "pantun"}, Category: "fun", Description: "Jokes receh acak", Handler: func(c *bot.Context) error {
		_, err := c.Reply("😂 " + util.PickRandom(jokes))
		return err
	}})
	r.Register(bot.Command{Name: "fakta", Category: "fun", Description: "Fakta unik dunia acak", Handler: func(c *bot.Context) error {
		_, err := c.Reply("🧠 *Fakta Unik:*\n" + util.PickRandom(fakta))
		return err
	}})

	// Couple system: tembak, terima, tolak, putus
	r.Register(bot.Command{
		Name: "tembak", Category: "fun", IsGroup: true, Description: "Tembak seseorang di grup (.tembak @user)",
		Handler: func(c *bot.Context) error {
			ts := c.TargetJIDs()
			if len(ts) == 0 {
				_, err := c.Reply("❌ Tag orang yang ingin kamu tembak!")
				return err
			}
			target := ts[0].String()
			if target == c.SenderStr {
				_, err := c.Reply("😅 Masa nembak diri sendiri sih!")
				return err
			}
			proposalMu.Lock()
			proposals[target] = c.SenderStr
			proposalMu.Unlock()
			_, err := c.ReplyMentions(fmt.Sprintf("💘 @%s menembak @%s!\nKetik *.terima* untuk menerima atau *.tolak* untuk menolak!", c.Sender.User, ts[0].User), []string{c.SenderStr, target})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "terima", Category: "fun", IsGroup: true, Description: "Terima tembakan seseorang",
		Handler: func(c *bot.Context) error {
			proposalMu.Lock()
			proposer, ok := proposals[c.SenderStr]
			if ok {
				delete(proposals, c.SenderStr)
			}
			proposalMu.Unlock()
			if !ok {
				_, err := c.Reply("❌ Tidak ada yang sedang menembak kamu.")
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) { u.Partner = proposer })
			c.DB.UpdateUser(proposer, func(u *database.User) { u.Partner = c.SenderStr })
			_, err := c.ReplyMentions(fmt.Sprintf("🎉 Selamat! @%s dan @%s sekarang resmi pacaran! 💖", strings.Split(proposer, "@")[0], c.Sender.User), []string{proposer, c.SenderStr})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "tolak", Category: "fun", IsGroup: true, Description: "Tolak tembakan seseorang",
		Handler: func(c *bot.Context) error {
			proposalMu.Lock()
			proposer, ok := proposals[c.SenderStr]
			if ok {
				delete(proposals, c.SenderStr)
			}
			proposalMu.Unlock()
			if !ok {
				_, err := c.Reply("❌ Tidak ada yang sedang menembak kamu.")
				return err
			}
			_, err := c.ReplyMentions(fmt.Sprintf("💔 Yahh... @%s menolak @%s. Sabar ya!", c.Sender.User, strings.Split(proposer, "@")[0]), []string{proposer, c.SenderStr})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "putus", Category: "fun", Description: "Putus dengan pasangan di bot",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Partner == "" {
				_, err := c.Reply("😅 Kamu kan jomblo, mau putus sama siapa?")
				return err
			}
			old := u.Partner
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.Partner = "" })
			c.DB.UpdateUser(old, func(usr *database.User) { usr.Partner = "" })
			_, err := c.Reply("💔 Kamu telah putus dari pasanganmu.")
			return err
		},
	})
}
