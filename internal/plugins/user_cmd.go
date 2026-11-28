package plugins

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

func registerUser(r *bot.Router) {
	r.Register(bot.Command{
		Name:        "profile",
		Aliases:     []string{"me", "my", "profil", "ceklimit", "limit"},
		Category:    "user",
		Description: "Melihat profil, level, energi, dan saldo kamu",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			status := "Free"
			if c.IsOwner() {
				status = "👑 Owner"
			} else if u.Premium {
				status = "💎 Premium"
			}
			reg := "Belum"
			if u.Registered {
				reg = fmt.Sprintf("Terdaftar (%d thn)", u.RegAge)
			}
			clanName := "-"
			if u.ClanID != "" {
				if cl := c.DB.GetClan(u.ClanID); cl != nil {
					clanName = cl.Name
				}
			}
			txt := fmt.Sprintf(
				"👤 *PROFIL PENGGUNA*\n"+
					"━━━━━━━━━━━━━━━━━━━━\n"+
					"• Nama: *%s*\n"+
					"• Status: *%s*\n"+
					"• Registrasi: *%s*\n"+
					"• Level: *%d* (EXP: %d/%d)\n"+
					"• Energi: *%d*\n"+
					"• Koin: *%s* | Bank: *%s*\n"+
					"• Clan: *%s*\n"+
					"• Total Hit: *%d*",
				u.Name, status, reg, u.Level, u.Exp, u.Level*1000,
				u.Energi, util.FormatNumber(u.Koin), util.FormatNumber(u.Bank), clanName, u.HitCount)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "daftar",
		Aliases:     []string{"register", "reg"},
		Category:    "user",
		Description: "Mendaftar sebagai member bot (.daftar nama.umur)",
		Usage:       ".daftar nama.umur",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Registered {
				_, err := c.Reply("✅ Kamu sudah terdaftar sebelumnya!")
				return err
			}
			parts := strings.Split(c.Text, ".")
			if len(parts) < 2 {
				_, err := c.Reply(fmt.Sprintf("❌ Format salah!\nContoh: *%sdaftar Neko.19*", c.Prefix))
				return err
			}
			name := strings.TrimSpace(parts[0])
			age, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if name == "" || err != nil || age < 5 || age > 100 {
				_, err := c.Reply("❌ Nama atau umur tidak valid (umur 5-100).")
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Registered = true
				usr.Name = name
				usr.RegAge = age
				usr.RegTime = time.Now().Unix()
				usr.Koin += int64(c.Cfg.Registration.RewardKoin)
				usr.Energi += c.Cfg.Registration.RewardEnergi
				usr.Exp += int64(c.Cfg.Registration.RewardExp)
			})
			_, err = c.Reply(fmt.Sprintf(
				"🎉 *PENDAFTARAN BERHASIL!*\n\n• Nama: *%s*\n• Umur: *%d*\n\n🎁 Bonus:\n+%s Koin | +%d Energi | +%d EXP",
				name, age, util.FormatNumber(int64(c.Cfg.Registration.RewardKoin)),
				c.Cfg.Registration.RewardEnergi, c.Cfg.Registration.RewardExp))
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "unreg",
		Aliases:     []string{"unregister"},
		Category:    "user",
		Description: "Menghapus status pendaftaran kamu",
		Handler: func(c *bot.Context) error {
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Registered = false
				usr.RegAge = 0
			})
			_, err := c.Reply("✅ Registrasi kamu berhasil dihapus.")
			return err
		},
	})

	claimHandler := func(key string, wait time.Duration, koin int64, energi int, exp int64, label string) bot.HandlerFunc {
		return func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			now := time.Now().Unix()
			if next, ok := u.Cooldowns[key]; ok && now < next {
				rem := util.FormatDuration(time.Duration(next-now) * time.Second)
				_, err := c.Reply(fmt.Sprintf("⏳ Kamu sudah klaim *%s*!\nTunggu *%s* lagi ya.", label, rem))
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Koin += koin
				usr.Energi += energi
				usr.Exp += exp
				usr.Cooldowns[key] = now + int64(wait.Seconds())
			})
			_, err := c.Reply(fmt.Sprintf("🎁 *KLAIM %s BERHASIL!*\n\n• +%s Koin\n• +%d Energi\n• +%d EXP",
				strings.ToUpper(label), util.FormatNumber(koin), energi, exp))
			return err
		}
	}

	r.Register(bot.Command{Name: "daily", Aliases: []string{"claim"}, Category: "user", Description: "Klaim hadiah harian", Handler: claimHandler("daily", 24*time.Hour, 5000, 25, 500, "Harian")})
	r.Register(bot.Command{Name: "weekly", Category: "user", Description: "Klaim hadiah mingguan", Handler: claimHandler("weekly", 7*24*time.Hour, 35000, 100, 3000, "Mingguan")})
	r.Register(bot.Command{Name: "monthly", Category: "user", Description: "Klaim hadiah bulanan", Handler: claimHandler("monthly", 30*24*time.Hour, 150000, 500, 15000, "Bulanan")})

	r.Register(bot.Command{
		Name:        "leaderboard",
		Aliases:     []string{"lb", "topkoin", "topglobal"},
		Category:    "user",
		Description: "Peringkat 10 user terkaya",
		Handler: func(c *bot.Context) error {
			top := c.DB.TopUsersByKoin(10)
			var b strings.Builder
			b.WriteString("🏆 *LEADERBOARD KOIN (TOP 10)*\n━━━━━━━━━━━━━━━━━━━━\n")
			for i, u := range top {
				name := u.Name
				if name == "" {
					name = strings.Split(u.JID, "@")[0]
				}
				b.WriteString(fmt.Sprintf("%d. *%s* — 💰 %s (Lv.%d)\n", i+1, name, util.FormatNumber(u.Koin+u.Bank), u.Level))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "toplevel",
		Aliases:     []string{"topexp", "rank"},
		Category:    "user",
		Description: "Peringkat 10 user level tertinggi",
		Handler: func(c *bot.Context) error {
			top := c.DB.TopUsersByLevel(10)
			var b strings.Builder
			b.WriteString("🌟 *LEADERBOARD LEVEL (TOP 10)*\n━━━━━━━━━━━━━━━━━━━━\n")
			for i, u := range top {
				name := u.Name
				if name == "" {
					name = strings.Split(u.JID, "@")[0]
				}
				b.WriteString(fmt.Sprintf("%d. *%s* — Lv.%d (EXP: %d)\n", i+1, name, u.Level, u.Exp))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "transfer",
		Aliases:     []string{"tf", "kirimkoin"},
		Category:    "user",
		Description: "Transfer koin ke user lain (.transfer @user jumlah)",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 || len(c.Args) < 2 {
				_, err := c.Reply(fmt.Sprintf("❌ Contoh: *%stransfer @user 5000*", c.Prefix))
				return err
			}
			amt, err := strconv.ParseInt(c.Args[len(c.Args)-1], 10, 64)
			if err != nil || amt <= 0 {
				_, err := c.Reply("❌ Jumlah koin tidak valid.")
				return err
			}
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Koin < amt {
				_, err := c.Reply("❌ Koin kamu tidak cukup!")
				return err
			}
			target := targets[0].String()
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.Koin -= amt })
			c.DB.UpdateUser(target, func(usr *database.User) { usr.Koin += amt })
			_, err = c.ReplyMentions(fmt.Sprintf("💸 Berhasil transfer *%s Koin* ke @%s!", util.FormatNumber(amt), targets[0].User), []string{target})
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "buyenergi",
		Aliases:     []string{"buylimit"},
		Category:    "user",
		Description: "Beli energi pakai koin (1 energi = 500 koin)",
		Handler: func(c *bot.Context) error {
			qty := 1
			if len(c.Args) > 0 {
				if n, err := strconv.Atoi(c.Args[0]); err == nil && n > 0 {
					qty = n
				}
			}
			cost := int64(qty) * 500
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Koin < cost {
				_, err := c.Reply(fmt.Sprintf("❌ Koin tidak cukup! Butuh *%s* koin untuk %d energi.", util.FormatNumber(cost), qty))
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Koin -= cost
				usr.Energi += qty
			})
			_, err := c.Reply(fmt.Sprintf("⚡ Berhasil membeli *%d Energi* seharga *%s Koin*!", qty, util.FormatNumber(cost)))
			return err
		},
	})
}
