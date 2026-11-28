package plugins

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/types"
	"nekonyan-project/internal/bot"
)

var (
	jpmMu          sync.RWMutex
	jpmBlacklist   = map[string]bool{}
	jpmRunning     atomic.Bool
	pushRunning    atomic.Bool
	pushStopSignal atomic.Bool
	pushDelaySec   atomic.Int64
)

func init() {
	pushDelaySec.Store(4)
}

func registerChannelAndJPM(r *bot.Router) {
	// ================= CHANNEL / SALURAN WHATSAPP (HyperMeow Native) =================
	r.Register(bot.Command{
		Name: "chinfo", Aliases: []string{"idch", "cekch"}, Category: "channel", Cooldown: 3,
		Description: "Cek info dan ID saluran WhatsApp dari link",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.chinfo https://whatsapp.com/channel/0029Vb...*")
				return err
			}
			meta, err := c.Client.GetNewsletterInfoWithInvite(c.Ctx, strings.TrimSpace(c.Text))
			if err != nil {
				return err
			}
			txt := fmt.Sprintf(
				"*INFO SALURAN WHATSAPP*\n\n"+
					"• Nama: *%s*\n"+
					"• ID: `%s`\n"+
					"• Subscriber: *%d*\n"+
					"• Deskripsi: %s",
				meta.ThreadMeta.Name.Text, meta.ID.String(), meta.ThreadMeta.SubscriberCount, meta.ThreadMeta.Description.Text,
			)
			_, err = c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "chfollow", Category: "channel", IsOwner: true,
		Description: "Follow saluran WhatsApp (.chfollow link_atau_id)",
		Handler: func(c *bot.Context) error {
			jid, err := resolveChannelJID(c, c.Text)
			if err != nil {
				return err
			}
			if err := c.Client.FollowNewsletter(c.Ctx, jid); err != nil {
				return err
			}
			_, err = c.Reply("Berhasil follow saluran `" + jid.String() + "`.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "chunfollow", Category: "channel", IsOwner: true,
		Description: "Unfollow saluran WhatsApp (.chunfollow link_atau_id)",
		Handler: func(c *bot.Context) error {
			jid, err := resolveChannelJID(c, c.Text)
			if err != nil {
				return err
			}
			if err := c.Client.UnfollowNewsletter(c.Ctx, jid); err != nil {
				return err
			}
			_, err = c.Reply("Berhasil unfollow saluran `" + jid.String() + "`.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "chmute", Category: "channel", IsOwner: true,
		Description: "Mute notifikasi saluran (.chmute link_atau_id)",
		Handler: func(c *bot.Context) error {
			jid, err := resolveChannelJID(c, c.Text)
			if err != nil {
				return err
			}
			if err := c.Client.NewsletterToggleMute(c.Ctx, jid, true); err != nil {
				return err
			}
			_, err = c.Reply("Saluran `" + jid.String() + "` berhasil di-mute.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "chunmute", Category: "channel", IsOwner: true,
		Description: "Unmute notifikasi saluran (.chunmute link_atau_id)",
		Handler: func(c *bot.Context) error {
			jid, err := resolveChannelJID(c, c.Text)
			if err != nil {
				return err
			}
			if err := c.Client.NewsletterToggleMute(c.Ctx, jid, false); err != nil {
				return err
			}
			_, err = c.Reply("Saluran `" + jid.String() + "` berhasil di-unmute.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "chcreate", Category: "channel", IsOwner: true,
		Description: "Buat saluran WhatsApp baru (.chcreate nama|deskripsi)",
		Handler: func(c *bot.Context) error {
			parts := strings.SplitN(c.Text, "|", 2)
			name := strings.TrimSpace(parts[0])
			if name == "" {
				_, err := c.Reply("Format: *.chcreate Nama Saluran|Deskripsi*")
				return err
			}
			desc := ""
			if len(parts) == 2 {
				desc = strings.TrimSpace(parts[1])
			}
			meta, err := c.Client.CreateNewsletter(c.Ctx, whatsmeow.CreateNewsletterParams{
				Name:        name,
				Description: desc,
			})
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("Saluran *%s* berhasil dibuat.\nID: `%s`", meta.ThreadMeta.Name.Text, meta.ID.String()))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "chpost", Aliases: []string{"jpmch"}, Category: "channel", IsOwner: true,
		Description: "Kirim pesan ke saluran WhatsApp (.chpost id_saluran|pesan)",
		Handler: func(c *bot.Context) error {
			parts := strings.SplitN(c.Text, "|", 2)
			if len(parts) < 2 {
				_, err := c.Reply("Format: *.chpost 120363xxx@newsletter|isi pesan*")
				return err
			}
			jid, err := resolveChannelJID(c, parts[0])
			if err != nil {
				return err
			}
			if _, err := c.SendText(jid, strings.TrimSpace(parts[1]), nil); err != nil {
				return err
			}
			_, err = c.Reply("Pesan berhasil dikirim ke saluran `" + jid.String() + "`.")
			return err
		},
	})

	// ================= JPM (Jasa Promosi / Broadcast Grup) =================
	r.Register(bot.Command{
		Name: "jpm", Aliases: []string{"jpmbasic"}, Category: "jpm", IsOwner: true,
		Description: "Kirim pesan JPM ke semua grup kecuali blacklist",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.jpm Promo hari ini!*")
				return err
			}
			if !jpmRunning.CompareAndSwap(false, true) {
				_, err := c.Reply("Proses JPM sedang berjalan.")
				return err
			}
			defer jpmRunning.Store(false)

			groups, err := c.Client.GetJoinedGroups(c.Ctx)
			if err != nil {
				return err
			}
			sent := 0
			delay := time.Duration(pushDelaySec.Load()) * time.Second
			for _, g := range groups {
				jpmMu.RLock()
				bl := jpmBlacklist[g.JID.String()]
				jpmMu.RUnlock()
				if bl {
					continue
				}
				if _, err := c.SendText(g.JID, c.Text, nil); err == nil {
					sent++
				}
				time.Sleep(delay)
			}
			_, err = c.Reply(fmt.Sprintf("JPM selesai terkirim ke *%d* dari *%d* grup.", sent, len(groups)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "jpmht", Aliases: []string{"jpmtag"}, Category: "jpm", IsOwner: true,
		Description: "Kirim pesan JPM dengan hidetag ke semua grup",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.jpmht Promo spesial!*")
				return err
			}
			if !jpmRunning.CompareAndSwap(false, true) {
				_, err := c.Reply("Proses JPM sedang berjalan.")
				return err
			}
			defer jpmRunning.Store(false)

			groups, err := c.Client.GetJoinedGroups(c.Ctx)
			if err != nil {
				return err
			}
			sent := 0
			delay := time.Duration(pushDelaySec.Load()) * time.Second
			for _, g := range groups {
				jpmMu.RLock()
				bl := jpmBlacklist[g.JID.String()]
				jpmMu.RUnlock()
				if bl {
					continue
				}
				var mentions []string
				for _, p := range g.Participants {
					mentions = append(mentions, p.JID.String())
				}
				if _, err := c.SendText(g.JID, c.Text, mentions); err == nil {
					sent++
				}
				time.Sleep(delay)
			}
			_, err = c.Reply(fmt.Sprintf("JPM Hidetag selesai terkirim ke *%d* grup.", sent))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "blacklistjpm", Category: "jpm", IsOwner: true, IsGroup: true,
		Description: "Toggle blacklist grup ini agar tidak menerima JPM",
		Handler: func(c *bot.Context) error {
			jpmMu.Lock()
			jpmBlacklist[c.Chat.String()] = !jpmBlacklist[c.Chat.String()]
			st := jpmBlacklist[c.Chat.String()]
			jpmMu.Unlock()
			if st {
				_, err := c.Reply("Grup ini dimasukkan ke *Blacklist JPM*.")
				return err
			}
			_, err := c.Reply("Grup ini dihapus dari *Blacklist JPM*.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "jpmstatus", Category: "jpm", IsOwner: true,
		Description: "Cek status proses JPM dan jeda kirim",
		Handler: func(c *bot.Context) error {
			jpmMu.RLock()
			blCount := len(jpmBlacklist)
			jpmMu.RUnlock()
			txt := fmt.Sprintf("*STATUS JPM & PUSH*\n\n• JPM Aktif: *%v*\n• PushKontak Aktif: *%v*\n• Jeda Kirim: *%d detik*\n• Grup Blacklist: *%d*",
				jpmRunning.Load(), pushRunning.Load(), pushDelaySec.Load(), blCount)
			_, err := c.Reply(txt)
			return err
		},
	})

	// ================= PUSHKONTAK =================
	r.Register(bot.Command{
		Name: "setjeda", Aliases: []string{"setdelaypushkontak"}, Category: "jpm", IsOwner: true,
		Description: "Atur jeda detik untuk JPM dan PushKontak (.setjeda 5)",
		Handler: func(c *bot.Context) error {
			sec, err := strconv.ParseInt(strings.TrimSpace(c.Text), 10, 64)
			if err != nil || sec < 2 || sec > 60 {
				_, err := c.Reply("Masukkan jeda antara 2 sampai 60 detik. Contoh: *.setjeda 5*")
				return err
			}
			pushDelaySec.Store(sec)
			_, err = c.Reply(fmt.Sprintf("Jeda kirim diatur ke *%d detik*.", sec))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "stoppush", Category: "jpm", IsOwner: true,
		Description: "Hentikan proses PushKontak yang sedang berjalan",
		Handler: func(c *bot.Context) error {
			pushStopSignal.Store(true)
			_, err := c.Reply("Sinyal berhenti dikirim ke proses PushKontak.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "pushkontak", Category: "jpm", IsOwner: true, IsGroup: true,
		Description: "Kirim pesan ke semua member grup ini dengan jeda aman",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.pushkontak Halo, save nomor ya*")
				return err
			}
			if !pushRunning.CompareAndSwap(false, true) {
				_, err := c.Reply("PushKontak sedang berjalan. Ketik *.stoppush* untuk menghentikan.")
				return err
			}
			defer func() {
				pushRunning.Store(false)
				pushStopSignal.Store(false)
			}()

			info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
			if err != nil {
				return err
			}
			_, _ = c.Reply(fmt.Sprintf("Memulai PushKontak ke *%d* member dengan jeda *%d detik*...", len(info.Participants), pushDelaySec.Load()))
			sent := 0
			delay := time.Duration(pushDelaySec.Load()) * time.Second
			for _, p := range info.Participants {
				if pushStopSignal.Load() {
					break
				}
				if c.Client.Store.ID != nil && p.JID.User == c.Client.Store.ID.User {
					continue
				}
				if _, err := c.SendText(p.JID, c.Text, nil); err == nil {
					sent++
				}
				time.Sleep(delay)
			}
			_, err = c.Reply(fmt.Sprintf("PushKontak selesai. Terkirim ke *%d* member.", sent))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "savekontak", Category: "jpm", IsOwner: true, IsGroup: true,
		Description: "Export semua kontak member grup menjadi file VCF",
		Handler: func(c *bot.Context) error {
			info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
			if err != nil {
				return err
			}
			var vcf strings.Builder
			for i, p := range info.Participants {
				vcf.WriteString("BEGIN:VCARD\nVERSION:3.0\n")
				vcf.WriteString(fmt.Sprintf("FN:Member %d - %s\n", i+1, info.Name))
				vcf.WriteString(fmt.Sprintf("TEL;TYPE=CELL:+%s\n", p.JID.User))
				vcf.WriteString("END:VCARD\n")
			}
			return c.SendDocument([]byte(vcf.String()), "kontak_grup.vcf", "text/vcard", fmt.Sprintf("Export *%d* kontak dari *%s*", len(info.Participants), info.Name))
		},
	})
}

func resolveChannelJID(c *bot.Context, raw string) (types.JID, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return types.EmptyJID, fmt.Errorf("masukkan link atau ID saluran")
	}
	if strings.Contains(raw, "whatsapp.com/channel/") {
		meta, err := c.Client.GetNewsletterInfoWithInvite(c.Ctx, raw)
		if err != nil {
			return types.EmptyJID, err
		}
		return meta.ID, nil
	}
	if !strings.Contains(raw, "@") {
		raw += "@newsletter"
	}
	return types.ParseJID(raw)
}
