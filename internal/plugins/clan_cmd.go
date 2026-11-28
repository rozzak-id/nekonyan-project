package plugins

import (
	"fmt"
	"strings"
	"time"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

func registerClan(r *bot.Router) {
	r.Register(bot.Command{
		Name: "clancreate", Category: "clan", Description: "Buat clan baru (biaya 10.000 koin)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.clancreate NekoSquad`")
				return err
			}
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.ClanID != "" {
				_, err := c.Reply("❌ Kamu sudah tergabung di sebuah clan! Keluar dulu dengan `.clanleave`.")
				return err
			}
			if u.Koin < 10000 {
				_, err := c.Reply("❌ Butuh 10.000 Koin untuk membuat clan.")
				return err
			}
			id := strings.ToLower(strings.ReplaceAll(c.Text, " ", "_"))
			if c.DB.GetClan(id) != nil {
				_, err := c.Reply("❌ Nama clan sudah dipakai!")
				return err
			}
			cl := &database.Clan{
				ID:      id,
				Name:    c.Text,
				Leader:  c.SenderStr,
				Members: []string{c.SenderStr},
				Level:   1,
				Created: time.Now().Unix(),
			}
			c.DB.SaveClan(cl)
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Koin -= 10000
				usr.ClanID = id
			})
			_, err := c.Reply(fmt.Sprintf("⚔️ Clan *%s* (`%s`) berhasil dibuat!", cl.Name, cl.ID))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "claninfo", Category: "clan", Description: "Lihat info clan kamu",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.ClanID == "" {
				_, err := c.Reply("❌ Kamu belum punya clan. Ketik `.clancreate <nama>` atau `.clanjoin <id>`.")
				return err
			}
			cl := c.DB.GetClan(u.ClanID)
			if cl == nil {
				_, err := c.Reply("❌ Data clan tidak ditemukan.")
				return err
			}
			txt := fmt.Sprintf("⚔️ *CLAN INFO: %s*\n━━━━━━━━━━━━━━━━━━━━\n• ID: `%s`\n• Leader: @%s\n• Level: *%d* (EXP: %d)\n• Menang/Kalah: *%dW / %dL*\n• Member: *%d* orang",
				cl.Name, cl.ID, strings.Split(cl.Leader, "@")[0], cl.Level, cl.Exp, cl.Wins, cl.Losses, len(cl.Members))
			_, err := c.ReplyMentions(txt, []string{cl.Leader})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "clanjoin", Category: "clan", Description: "Gabung ke clan (.clanjoin id_clan)",
		Handler: func(c *bot.Context) error {
			id := strings.ToLower(strings.TrimSpace(c.Text))
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.ClanID != "" {
				_, err := c.Reply("❌ Keluar dari clan sekarang dulu dengan `.clanleave`.")
				return err
			}
			cl := c.DB.GetClan(id)
			if cl == nil {
				_, err := c.Reply("❌ Clan tidak ditemukan.")
				return err
			}
			cl.Members = append(cl.Members, c.SenderStr)
			c.DB.SaveClan(cl)
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.ClanID = id })
			_, err := c.Reply(fmt.Sprintf("✅ Kamu berhasil bergabung ke clan *%s*!", cl.Name))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "clanleave", Category: "clan", Description: "Keluar dari clan saat ini",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.ClanID == "" {
				_, err := c.Reply("❌ Kamu tidak berada di clan manapun.")
				return err
			}
			cl := c.DB.GetClan(u.ClanID)
			if cl != nil {
				if cl.Leader == c.SenderStr {
					for _, m := range cl.Members {
						c.DB.UpdateUser(m, func(usr *database.User) { usr.ClanID = "" })
					}
					c.DB.DeleteClan(cl.ID)
					_, err := c.Reply("💥 Karena kamu Leader, clan *" + cl.Name + "* telah dibubarkan.")
					return err
				}
				var rem []string
				for _, m := range cl.Members {
					if m != c.SenderStr {
						rem = append(rem, m)
					}
				}
				cl.Members = rem
				c.DB.SaveClan(cl)
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.ClanID = "" })
			_, err := c.Reply("👋 Kamu telah keluar dari clan.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "clanwar", Category: "clan", Cooldown: 60, Description: "Perang clan melawan clan lain (.clanwar id_lawan)",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.ClanID == "" {
				_, err := c.Reply("❌ Kamu belum punya clan.")
				return err
			}
			myClan := c.DB.GetClan(u.ClanID)
			enemy := c.DB.GetClan(strings.ToLower(strings.TrimSpace(c.Text)))
			if enemy == nil || enemy.ID == myClan.ID {
				_, err := c.Reply("❌ Masukkan ID clan lawan yang valid. Cek di `.clanleaderboard`.")
				return err
			}
			myPower := len(myClan.Members)*50 + myClan.Level*30 + util.RandInt(1, 100)
			enPower := len(enemy.Members)*50 + enemy.Level*30 + util.RandInt(1, 100)
			if myPower >= enPower {
				myClan.Wins++
				myClan.Exp += 500
				enemy.Losses++
				c.DB.SaveClan(myClan)
				c.DB.SaveClan(enemy)
				c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.Koin += 5000 })
				_, err := c.Reply(fmt.Sprintf("⚔️ *CLAN WAR!*\n\n*%s* (%d) vs *%s* (%d)\n🏆 *%s MENANG!* (+500 Clan EXP, +5.000 Koin)", myClan.Name, myPower, enemy.Name, enPower, myClan.Name))
				return err
			}
			enemy.Wins++
			myClan.Losses++
			c.DB.SaveClan(myClan)
			c.DB.SaveClan(enemy)
			_, err := c.Reply(fmt.Sprintf("⚔️ *CLAN WAR!*\n\n*%s* (%d) vs *%s* (%d)\n💀 *%s KALAH!*", myClan.Name, myPower, enemy.Name, enPower, myClan.Name))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "clanleaderboard", Aliases: []string{"clanlb"}, Category: "clan", Description: "Peringkat clan terbaik",
		Handler: func(c *bot.Context) error {
			list := c.DB.AllClans()
			if len(list) == 0 {
				_, err := c.Reply("📭 Belum ada clan yang terdaftar.")
				return err
			}
			var b strings.Builder
			b.WriteString("🏆 *CLAN LEADERBOARD*\n━━━━━━━━━━━━━━━━━━━━\n")
			for i, cl := range list {
				if i >= 10 {
					break
				}
				b.WriteString(fmt.Sprintf("%d. *%s* (`%s`) — %dW/%dL (%d member)\n", i+1, cl.Name, cl.ID, cl.Wins, cl.Losses, len(cl.Members)))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})
}
