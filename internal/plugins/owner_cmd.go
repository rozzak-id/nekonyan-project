package plugins

import (
	"fmt"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/config"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

func registerOwner(r *bot.Router) {
	r.Register(bot.Command{
		Name: "self", Category: "owner", IsOwner: true, Description: "Ubah bot ke mode SELF (khusus owner)",
		Handler: func(c *bot.Context) error {
			c.Cfg.SetMode("self")
			_, err := c.Reply("🔒 Bot diubah ke mode *SELF* (hanya owner).")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "public", Category: "owner", IsOwner: true, Description: "Ubah bot ke mode PUBLIC (semua user)",
		Handler: func(c *bot.Context) error {
			c.Cfg.SetMode("public")
			_, err := c.Reply("🌐 Bot diubah ke mode *PUBLIC* (semua user).")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "setprefix", Category: "owner", IsOwner: true, Description: "Ganti prefix command bot",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan prefix baru. Contoh: `.setprefix !`")
				return err
			}
			c.Cfg.SetPrefix(c.Text)
			_, err := c.Reply(fmt.Sprintf("✅ Prefix bot diubah menjadi `%s`", c.Text))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "setbotname", Category: "owner", IsOwner: true, Description: "Ganti nama bot",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan nama bot baru.")
				return err
			}
			c.Cfg.Bot.Name = c.Text
			_ = c.Cfg.Save()
			_, err := c.Reply(fmt.Sprintf("✅ Nama bot diubah menjadi *%s*", c.Text))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "setbio", Category: "owner", IsOwner: true, Description: "Ganti bio/status WhatsApp bot",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan teks bio baru.")
				return err
			}
			txt := c.Text
			if err := c.Client.SetStatusMessage(c.Ctx, types.SetStatusInput{Text: &txt}); err != nil {
				return err
			}
			_, err := c.Reply("✅ Bio WhatsApp bot berhasil diperbarui!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "addowner", Category: "owner", IsOwner: true, Description: "Tambah owner tambahan",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			num := config.NormalizePhone(targets[0].User)
			c.DB.AddExtraOwner(num)
			_, err := c.Reply(fmt.Sprintf("👑 Nomor *%s* ditambahkan sebagai Owner!", num))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "delowner", Category: "owner", IsOwner: true, Description: "Hapus owner tambahan",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			num := config.NormalizePhone(targets[0].User)
			if c.DB.DelExtraOwner(num) {
				_, err := c.Reply(fmt.Sprintf("✅ Nomor *%s* dihapus dari Owner.", num))
				return err
			}
			_, err := c.Reply("❌ Nomor tidak ditemukan di daftar owner tambahan.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "listowner", Category: "owner", IsOwner: true, Description: "Lihat daftar semua owner",
		Handler: func(c *bot.Context) error {
			all := append([]string{}, c.Cfg.Owner.Numbers...)
			all = append(all, c.DB.GetExtraOwners()...)
			_, err := c.Reply("👑 *DAFTAR OWNER*\n\n• " + strings.Join(all, "\n• "))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "addprem", Category: "owner", IsOwner: true, Description: "Tambah user premium (.addprem @user [hari])",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			days := 30
			if len(c.Args) >= 2 {
				if d, err := strconv.Atoi(c.Args[len(c.Args)-1]); err == nil && d > 0 {
					days = d
				}
			}
			until := time.Now().Add(time.Duration(days) * 24 * time.Hour).Unix()
			c.DB.UpdateUser(targets[0].String(), func(u *database.User) {
				u.Premium = true
				u.PremiumUntil = until
				u.Energi = c.Cfg.Energi.Premium
			})
			_, err := c.ReplyMentions(fmt.Sprintf("💎 @%s sekarang *Premium* selama *%d hari*!", targets[0].User, days), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "delprem", Category: "owner", IsOwner: true, Description: "Hapus status premium user",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			c.DB.UpdateUser(targets[0].String(), func(u *database.User) {
				u.Premium = false
				u.PremiumUntil = 0
			})
			_, err := c.ReplyMentions(fmt.Sprintf("✅ Status Premium @%s telah dicabut.", targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "ban", Category: "owner", IsOwner: true, Description: "Ban user dari penggunaan bot",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			c.DB.UpdateUser(targets[0].String(), func(u *database.User) { u.Banned = true })
			_, err := c.ReplyMentions(fmt.Sprintf("🚫 @%s telah *dibanned* dari bot.", targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "unban", Category: "owner", IsOwner: true, Description: "Unban user",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			c.DB.UpdateUser(targets[0].String(), func(u *database.User) { u.Banned = false })
			_, err := c.ReplyMentions(fmt.Sprintf("✅ @%s telah *di-unban*.", targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "listban", Category: "owner", IsOwner: true, Description: "Lihat daftar user yang dibanned",
		Handler: func(c *bot.Context) error {
			var list []string
			for _, u := range c.DB.AllUsers() {
				if u.Banned {
					list = append(list, "• "+strings.Split(u.JID, "@")[0]+" ("+u.Name+")")
				}
			}
			if len(list) == 0 {
				_, err := c.Reply("✅ Tidak ada user yang dibanned.")
				return err
			}
			_, err := c.Reply("🚫 *DAFTAR BANNED*\n\n" + strings.Join(list, "\n"))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "addkoin", Category: "owner", IsOwner: true, Description: "Tambah koin user (.addkoin @user jumlah)",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 || len(c.Args) < 2 {
				_, err := c.Reply("❌ Contoh: `.addkoin @user 50000`")
				return err
			}
			amt, err := strconv.ParseInt(c.Args[len(c.Args)-1], 10, 64)
			if err != nil {
				return fmt.Errorf("jumlah tidak valid")
			}
			c.DB.UpdateUser(targets[0].String(), func(u *database.User) { u.Koin += amt })
			_, err = c.ReplyMentions(fmt.Sprintf("💰 +%s Koin diberikan ke @%s!", util.FormatNumber(amt), targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "addenergi", Aliases: []string{"addlimit"}, Category: "owner", IsOwner: true, Description: "Tambah energi user (.addenergi @user jumlah)",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 || len(c.Args) < 2 {
				_, err := c.Reply("❌ Contoh: `.addenergi @user 100`")
				return err
			}
			amt, err := strconv.Atoi(c.Args[len(c.Args)-1])
			if err != nil {
				return fmt.Errorf("jumlah tidak valid")
			}
			c.DB.UpdateUser(targets[0].String(), func(u *database.User) { u.Energi += amt })
			_, err = c.ReplyMentions(fmt.Sprintf("⚡ +%d Energi diberikan ke @%s!", amt, targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "resetlimit", Aliases: []string{"resetenergi"}, Category: "owner", IsOwner: true, Description: "Reset energi semua user",
		Handler: func(c *bot.Context) error {
			n := c.DB.ResetAllEnergi(c.Cfg.Energi.Default, c.Cfg.Energi.Premium)
			_, err := c.Reply(fmt.Sprintf("🔄 Energi berhasil direset untuk *%d* user!", n))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "bcgc", Aliases: []string{"broadcast", "bc"}, Category: "owner", IsOwner: true, Description: "Broadcast pesan ke semua grup",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan teks broadcast.")
				return err
			}
			groups, err := c.Client.GetJoinedGroups(c.Ctx)
			if err != nil {
				return err
			}
			msg := fmt.Sprintf("📢 *BROADCAST — %s*\n━━━━━━━━━━━━━━━━━━━━\n\n%s", c.Cfg.Bot.Name, c.Text)
			sent := 0
			for _, g := range groups {
				if _, err := c.SendText(g.JID, msg, nil); err == nil {
					sent++
				}
				time.Sleep(800 * time.Millisecond)
			}
			_, err = c.Reply(fmt.Sprintf("✅ Broadcast terkirim ke *%d/%d* grup.", sent, len(groups)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "join", Category: "owner", IsOwner: true, Description: "Join grup via link invite",
		Handler: func(c *bot.Context) error {
			if !strings.Contains(c.Text, "chat.whatsapp.com/") {
				_, err := c.Reply("❌ Masukkan link grup WhatsApp yang valid.")
				return err
			}
			parts := strings.Split(c.Text, "chat.whatsapp.com/")
			code := strings.Fields(parts[1])[0]
			jid, err := c.Client.JoinGroupWithLink(c.Ctx, code)
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("✅ Berhasil join grup: `%s`", jid.String()))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "leave", Category: "owner", IsOwner: true, IsGroup: true, Description: "Keluar dari grup ini",
		Handler: func(c *bot.Context) error {
			_, _ = c.Reply("👋 Sampai jumpa semuanya! Bot pamit keluar dari grup.")
			return c.Client.LeaveGroup(c.Ctx, c.Chat)
		},
	})

	r.Register(bot.Command{
		Name: "block", Category: "owner", IsOwner: true, Description: "Blokir nomor target",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			_, err := c.Client.UpdateBlocklist(c.Ctx, targets[0], events.BlocklistChangeActionBlock, "")
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("🚫 Berhasil memblokir *%s*", targets[0].User))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "unblock", Category: "owner", IsOwner: true, Description: "Buka blokir nomor target",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau masukkan nomor target.")
				return err
			}
			_, err := c.Client.UpdateBlocklist(c.Ctx, targets[0], events.BlocklistChangeActionUnblock, "")
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("✅ Berhasil membuka blokir *%s*", targets[0].User))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "autoread", Aliases: []string{"read"}, Category: "owner", IsOwner: true, Description: "Toggle auto-read pesan on atau off",
		Handler: func(c *bot.Context) error {
			arg := strings.ToLower(strings.TrimSpace(c.Text))
			switch arg {
			case "on":
				c.Cfg.Features.AutoRead = true
			case "off":
				c.Cfg.Features.AutoRead = false
			case "":
				c.Cfg.Features.AutoRead = !c.Cfg.Features.AutoRead
			default:
				_, err := c.Reply(fmt.Sprintf("Gunakan: *%sread on* atau *%sread off*", c.Prefix, c.Prefix))
				return err
			}
			_ = c.Cfg.Save()
			status := "OFF"
			if c.Cfg.Features.AutoRead {
				status = "ON"
			}
			_, err := c.Reply(fmt.Sprintf("Auto-Read sekarang *%s*.", status))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "autotyping", Category: "owner", IsOwner: true, Description: "Toggle auto-typing (on/off)",
		Handler: func(c *bot.Context) error {
			c.Cfg.Features.AutoTyping = strings.ToLower(c.Text) == "on" || (c.Text == "" && !c.Cfg.Features.AutoTyping)
			_ = c.Cfg.Save()
			_, err := c.Reply(fmt.Sprintf("✅ AutoTyping: *%v*", c.Cfg.Features.AutoTyping))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "anticall", Category: "owner", IsOwner: true, Description: "Toggle anti-call (on/off)",
		Handler: func(c *bot.Context) error {
			c.Cfg.Features.AntiCall = strings.ToLower(c.Text) == "on" || (c.Text == "" && !c.Cfg.Features.AntiCall)
			_ = c.Cfg.Save()
			_, err := c.Reply(fmt.Sprintf("✅ AntiCall: *%v*", c.Cfg.Features.AntiCall))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "backup", Category: "owner", IsOwner: true, Description: "Simpan & backup database sekarang",
		Handler: func(c *bot.Context) error {
			if err := c.DB.Save(); err != nil {
				return err
			}
			_, err := c.Reply("💾 Database berhasil disimpan ke disk!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "exec", Aliases: []string{"$", "shell"}, Category: "owner", IsOwner: true, Description: "Jalankan perintah shell (khusus owner)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan perintah shell.")
				return err
			}
			var cmd *exec.Cmd
			if runtime.GOOS == "windows" {
				cmd = exec.Command("powershell", "-NoProfile", "-Command", c.Text)
			} else {
				cmd = exec.Command("sh", "-c", c.Text)
			}
			out, err := cmd.CombinedOutput()
			res := strings.TrimSpace(string(out))
			if res == "" && err != nil {
				res = err.Error()
			}
			if res == "" {
				res = "(no output)"
			}
			_, rerr := c.Reply("```" + util.Truncate(res, 3500) + "```")
			return rerr
		},
	})
}
