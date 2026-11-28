package plugins

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

type gameSession struct {
	Game     string
	Question string
	Answer   string
	Reward   int64
	Expires  time.Time
}

var (
	gameMu       sync.Mutex
	activeGames  = map[string]*gameSession{} // chatJID -> active session
)

type qaPair struct{ Q, A string }

var bankTebakKata = []qaPair{
	{"Hewan berkaki 4 yang suka mengeong", "kucing"},
	{"Ibu kota negara Jepang", "tokyo"},
	{"Planet terbesar di tata surya", "jupiter"},
	{"Bahasa pemrograman berlambang gopher biru", "golang"},
	{"Buah berwarna kuning yang disukai monyet", "pisang"},
	{"Alat musik gesek bersenar empat", "biola"},
	{"Gunung tertinggi di dunia", "everest"},
	{"Benua terbesar di dunia", "asia"},
}

var bankCakLontong = []qaPair{
	{"Matahari tenggelam di sebelah...", "gawat"},
	{"Orang yang mengemudikan pesawat disebut...", "berani"},
	{"Hewan yang suka makan rumput dan berkaki empat", "sapi"},
	{"Pintu yang tidak bisa dibuka walau didorong 10 orang", "pintu geser"},
	{"Kalau lapar enaknya makan...", "nasi"},
}

var bankAsahOtak = []qaPair{
	{"Semakin diisi semakin ringan, apakah aku?", "balon"},
	{"Aku punya leher tapi tak punya kepala, apakah aku?", "botol"},
	{"Aku selalu datang tapi tidak pernah tiba hari ini, apakah aku?", "besok"},
	{"Benda apa yang punya banyak gigi tapi tidak bisa menggigit?", "sisir"},
	{"Makin dipotong makin panjang, apakah aku?", "celana"},
}

var bankSusunKata = []qaPair{
	{"N - A - Y - N - O - K - E - N", "nekonyan"},
	{"A - W - S - A - P - T - H - P", "whatsapp"},
	{"O - M - P - U - K - T - E - R", "komputer"},
	{"I - N - D - O - N - E - S - I - A", "indonesia"},
	{"P - R - O - G - R - A - M - M - E - R", "programmer"},
}

func startQuiz(c *bot.Context, gameName string, pool []qaPair, reward int64) error {
	chat := c.Chat.String()
	gameMu.Lock()
	if cur, ok := activeGames[chat]; ok && time.Now().Before(cur.Expires) {
		gameMu.Unlock()
		_, err := c.Reply(fmt.Sprintf("⚠️ Masih ada game *%s* yang berlangsung di chat ini!\nKetik `.nyerah` untuk mengakhiri atau `.hint` untuk bantuan.", cur.Game))
		return err
	}
	pick := util.PickRandom(pool)
	activeGames[chat] = &gameSession{
		Game:     gameName,
		Question: pick.Q,
		Answer:   strings.ToLower(strings.TrimSpace(pick.A)),
		Reward:   reward,
		Expires:  time.Now().Add(60 * time.Second),
	}
	gameMu.Unlock()
	_, err := c.Reply(fmt.Sprintf(
		"🎯 *GAME: %s*\n━━━━━━━━━━━━━━━━━━━━\n❓ %s\n\n⏱️ Waktu: *60 detik* | 💰 Hadiah: *%s Koin*\n_Langsung ketik jawabanmu di chat! (`.hint` / `.nyerah`)_",
		strings.ToUpper(gameName), pick.Q, util.FormatNumber(reward)))
	return err
}

func registerGame(r *bot.Router) {
	// Passive answer listener
	r.RegisterPassive(func(c *Context) bool {
		return false
	})
	_ = registerGameListener(r)

	r.Register(bot.Command{Name: "tebakkata", Aliases: []string{"siapakahaku", "tebaktebakan"}, Category: "game", Cooldown: 3, Description: "Game tebak kata berhadiah koin", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Tebak Kata", bankTebakKata, 2500)
	}})
	r.Register(bot.Command{Name: "caklontong", Category: "game", Cooldown: 3, Description: "Game teka-teki Cak Lontong", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Cak Lontong", bankCakLontong, 3000)
	}})
	r.Register(bot.Command{Name: "asahotak", Aliases: []string{"riddle", "tekateki"}, Category: "game", Cooldown: 3, Description: "Game asah otak / teka-teki", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Asah Otak", bankAsahOtak, 3000)
	}})
	r.Register(bot.Command{Name: "susunkata", Aliases: []string{"kataacak"}, Category: "game", Cooldown: 3, Description: "Game susun huruf acak menjadi kata", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Susun Kata", bankSusunKata, 2500)
	}})

	r.Register(bot.Command{
		Name: "math", Aliases: []string{"kuismath"}, Category: "game", Cooldown: 3, Description: "Kuis berhitung cepat berhadiah koin",
		Handler: func(c *bot.Context) error {
			a, b := util.RandInt(10, 99), util.RandInt(10, 99)
			ops := []string{"+", "-", "*"}
			op := util.PickRandom(ops)
			var ans int
			switch op {
			case "+":
				ans = a + b
			case "-":
				ans = a - b
			case "*":
				a, b = util.RandInt(3, 19), util.RandInt(3, 15)
				ans = a * b
			}
			return startQuiz(c, "Kuis Matematika", []qaPair{{fmt.Sprintf("Berapa hasil dari *%d %s %d* ?", a, op, b), strconv.Itoa(ans)}}, 2000)
		},
	})

	r.Register(bot.Command{
		Name: "hint", Category: "game", Description: "Minta petunjuk jawaban game yang sedang aktif",
		Handler: func(c *bot.Context) error {
			gameMu.Lock()
			s, ok := activeGames[c.Chat.String()]
			gameMu.Unlock()
			if !ok || time.Now().After(s.Expires) {
				_, err := c.Reply("❌ Tidak ada game aktif di chat ini.")
				return err
			}
			var masked strings.Builder
			for i, r := range s.Answer {
				if r == ' ' || i == 0 || i == len(s.Answer)-1 {
					masked.WriteRune(r)
				} else {
					masked.WriteRune('_')
				}
			}
			_, err := c.Reply("💡 *Hint:* `" + masked.String() + "`")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "nyerah", Aliases: []string{"skipgame"}, Category: "game", Description: "Menyerah dari game yang sedang aktif",
		Handler: func(c *bot.Context) error {
			gameMu.Lock()
			s, ok := activeGames[c.Chat.String()]
			if ok {
				delete(activeGames, c.Chat.String())
			}
			gameMu.Unlock()
			if !ok {
				_, err := c.Reply("❌ Tidak ada game aktif.")
				return err
			}
			_, err := c.Reply(fmt.Sprintf("🏳️ Game *%s* dihentikan.\nJawaban yang benar: *%s*", s.Game, s.Answer))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "slot", Category: "game", Cooldown: 4, Description: "Mesin slot virtual (.slot [taruhan])",
		Handler: func(c *bot.Context) error {
			bet := int64(500)
			if len(c.Args) > 0 {
				if n, err := strconv.ParseInt(c.Args[0], 10, 64); err == nil && n >= 100 {
					bet = n
				}
			}
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Koin < bet {
				_, err := c.Reply("❌ Koin kamu tidak cukup!")
				return err
			}
			icons := []string{"🍒", "🍋", "🍇", "💎", "7️⃣", "🐱"}
			a, b, d := util.PickRandom(icons), util.PickRandom(icons), util.PickRandom(icons)
			var delta int64
			var msg string
			if a == b && b == d {
				delta = bet * 5
				msg = fmt.Sprintf("🎉 *JACKPOT!* Kamu menang *+%s Koin*!", util.FormatNumber(delta))
			} else if a == b || b == d || a == d {
				delta = bet
				msg = fmt.Sprintf("✨ *MENANG!* Kamu dapat *+%s Koin*!", util.FormatNumber(delta))
			} else {
				delta = -bet
				msg = fmt.Sprintf("😢 *KALAH!* Kamu kehilangan *%s Koin*.", util.FormatNumber(bet))
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.Koin += delta })
			_, err := c.Reply(fmt.Sprintf("🎰 *SLOT MACHINE*\n\n[ %s | %s | %s ]\n\n%s", a, b, d, msg))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "suit", Category: "game", Cooldown: 2, Description: "Main suit lawan bot (.suit batu/gunting/kertas)",
		Handler: func(c *bot.Context) error {
			pick := strings.ToLower(strings.TrimSpace(c.Text))
			if pick != "batu" && pick != "gunting" && pick != "kertas" {
				_, err := c.Reply("❌ Pilih: `.suit batu`, `.suit gunting`, atau `.suit kertas`")
				return err
			}
			botPick := util.PickRandom([]string{"batu", "gunting", "kertas"})
			res := "🤝 *SERI!*"
			var reward int64
			if (pick == "batu" && botPick == "gunting") || (pick == "gunting" && botPick == "kertas") || (pick == "kertas" && botPick == "batu") {
				reward = 500
				res = "🏆 *KAMU MENANG!* (+500 Koin)"
				c.DB.UpdateUser(c.SenderStr, func(u *database.User) { u.Koin += reward })
			} else if pick != botPick {
				res = "😢 *KAMU KALAH!*"
			}
			_, err := c.Reply(fmt.Sprintf("✊✌️✋ *SUIT*\n\nKamu: *%s*\nBot: *%s*\n\n%s", pick, botPick, res))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "tebakangka", Category: "game", Cooldown: 3, Description: "Tebak angka 1-10 (.tebakangka 7)",
		Handler: func(c *bot.Context) error {
			n, err := strconv.Atoi(strings.TrimSpace(c.Text))
			if err != nil || n < 1 || n > 10 {
				_, err := c.Reply("❌ Masukkan angka 1-10. Contoh: `.tebakangka 7`")
				return err
			}
			secret := rand.Intn(10) + 1
			if n == secret {
				c.DB.UpdateUser(c.SenderStr, func(u *database.User) { u.Koin += 3000 })
				_, err := c.Reply(fmt.Sprintf("🎉 *BENAR!* Angkanya adalah *%d*! Kamu dapat *+3.000 Koin*!", secret))
				return err
			}
			_, err = c.Reply(fmt.Sprintf("❌ Salah! Angka yang benar adalah *%d*.", secret))
			return err
		},
	})
}

// Context alias helper for game passive listener
type Context = bot.Context

func registerGameListener(r *bot.Router) bool {
	r.RegisterPassive(func(c *bot.Context) bool {
		if c.Body == "" || strings.HasPrefix(c.Body, c.Cfg.GetPrefix()) {
			return false
		}
		chat := c.Chat.String()
		gameMu.Lock()
		s, ok := activeGames[chat]
		if !ok {
			gameMu.Unlock()
			return false
		}
		if time.Now().After(s.Expires) {
			delete(activeGames, chat)
			gameMu.Unlock()
			return false
		}
		if strings.EqualFold(strings.TrimSpace(c.Body), s.Answer) {
			delete(activeGames, chat)
			gameMu.Unlock()
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) {
				u.Koin += s.Reward
				u.Exp += 250
			})
			_, _ = c.Reply(fmt.Sprintf("🎉 *BENAR!* %s menjawab *%s*!\n💰 Hadiah: *+%s Koin* & *+250 EXP*", c.PushName, s.Answer, util.FormatNumber(s.Reward)))
			return true
		}
		gameMu.Unlock()
		return false
	})
	return true
}
