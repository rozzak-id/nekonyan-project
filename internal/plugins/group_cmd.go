package plugins

import (
	"fmt"
	"strings"
	"time"

	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/types"
	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
)

func registerGroup(r *bot.Router) {
	r.Register(bot.Command{
		Name: "kick", Aliases: []string{"remove", "tendang"}, Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Mengeluarkan member dari grup",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau balas pesan member yang ingin di-kick.")
				return err
			}
			_, err := c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, targets, whatsmeow.ParticipantChangeRemove)
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("👢 Berhasil mengeluarkan *%d* member.", len(targets)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "add", Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Menambahkan member ke grup (.add 628xxx)",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Masukkan nomor yang ingin ditambahkan.")
				return err
			}
			_, err := c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, targets, whatsmeow.ParticipantChangeAdd)
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("✅ Permintaan tambah *%d* member diproses.", len(targets)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "promote", Aliases: []string{"jadimin"}, Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Menjadikan member sebagai admin grup",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau balas pesan member.")
				return err
			}
			_, err := c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, targets, whatsmeow.ParticipantChangePromote)
			if err != nil {
				return err
			}
			_, err = c.Reply("👑 Berhasil mempromosikan member menjadi Admin!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "demote", Aliases: []string{"unadmin"}, Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Mencabut jabatan admin grup",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau balas pesan admin.")
				return err
			}
			_, err := c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, targets, whatsmeow.ParticipantChangeDemote)
			if err != nil {
				return err
			}
			_, err = c.Reply("⬇️ Berhasil mencabut jabatan Admin.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "tagall", Category: "group", IsGroup: true, IsAdmin: true,
		Description: "Mention semua anggota grup",
		Handler: func(c *bot.Context) error {
			info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
			if err != nil {
				return err
			}
			var mentions []string
			var b strings.Builder
			b.WriteString(fmt.Sprintf("📢 *TAG ALL — %s*\n", info.Name))
			if c.Text != "" {
				b.WriteString(fmt.Sprintf("Pesan: %s\n", c.Text))
			}
			b.WriteString("━━━━━━━━━━━━━━━━━━━━\n")
			for _, p := range info.Participants {
				mentions = append(mentions, p.JID.String())
				b.WriteString(fmt.Sprintf("▸ @%s\n", p.JID.User))
			}
			_, err = c.ReplyMentions(b.String(), mentions)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "hidetag", Aliases: []string{"h", "ht"}, Category: "group", IsGroup: true, IsAdmin: true,
		Description: "Kirim pesan dengan mention tersembunyi ke semua member",
		Handler: func(c *bot.Context) error {
			info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
			if err != nil {
				return err
			}
			var mentions []string
			for _, p := range info.Participants {
				mentions = append(mentions, p.JID.String())
			}
			txt := c.Text
			if txt == "" {
				txt = c.QuotedText()
			}
			if txt == "" {
				txt = "📢 Pengumuman grup!"
			}
			_, err = c.SendText(c.Chat, txt, mentions)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "group", Aliases: []string{"gc"}, Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Buka atau tutup grup (.group open / .group close)",
		Handler: func(c *bot.Context) error {
			arg := strings.ToLower(c.Text)
			switch arg {
			case "open", "buka":
				if err := c.Client.SetGroupAnnounce(c.Ctx, c.Chat, false); err != nil {
					return err
				}
				_, err := c.Reply("🔓 Grup telah *DIBUKA*! Semua member bisa mengirim pesan.")
				return err
			case "close", "tutup":
				if err := c.Client.SetGroupAnnounce(c.Ctx, c.Chat, true); err != nil {
					return err
				}
				_, err := c.Reply("🔒 Grup telah *DITUTUP*! Hanya admin yang bisa mengirim pesan.")
				return err
			default:
				_, err := c.Reply(fmt.Sprintf("❌ Gunakan: *%sgroup open* atau *%sgroup close*", c.Prefix, c.Prefix))
				return err
			}
		},
	})

	r.Register(bot.Command{
		Name: "setnamegc", Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Ubah nama grup",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan nama grup baru.")
				return err
			}
			if err := c.Client.SetGroupName(c.Ctx, c.Chat, c.Text); err != nil {
				return err
			}
			_, err := c.Reply("✅ Nama grup berhasil diubah!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "setdesc", Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Ubah deskripsi grup",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan deskripsi baru.")
				return err
			}
			if err := c.Client.SetGroupTopic(c.Ctx, c.Chat, "", "", c.Text); err != nil {
				return err
			}
			_, err := c.Reply("✅ Deskripsi grup berhasil diubah!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "linkgc", Aliases: []string{"linkgrup"}, Category: "group", IsGroup: true, IsBotAdmin: true,
		Description: "Ambil link invite grup",
		Handler: func(c *bot.Context) error {
			link, err := c.Client.GetGroupInviteLink(c.Ctx, c.Chat, false)
			if err != nil {
				return err
			}
			_, err = c.Reply("🔗 *Link Grup:*\n" + link)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "revoke", Aliases: []string{"resetlink"}, Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Reset link invite grup",
		Handler: func(c *bot.Context) error {
			link, err := c.Client.GetGroupInviteLink(c.Ctx, c.Chat, true)
			if err != nil {
				return err
			}
			_, err = c.Reply("🔄 *Link Grup Baru:*\n" + link)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "infogc", Aliases: []string{"groupinfo"}, Category: "group", IsGroup: true,
		Description: "Tampilkan informasi grup & status proteksi",
		Handler: func(c *bot.Context) error {
			info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
			if err != nil {
				return err
			}
			g := c.DB.GetGroup(c.Chat.String())
			admins := 0
			for _, p := range info.Participants {
				if p.IsAdmin || p.IsSuperAdmin {
					admins++
				}
			}
			onoff := func(v bool) string {
				if v {
					return "✅"
				}
				return "❌"
			}
			txt := fmt.Sprintf(
				"👥 *INFO GRUP*\n━━━━━━━━━━━━━━━━━━━━\n"+
					"• Nama: *%s*\n• Member: *%d* (Admin: %d)\n• Deskripsi: %s\n\n"+
					"🛡️ *PROTEKSI & FITUR GRUP:*\n"+
					"Welcome: %s | Goodbye: %s\n"+
					"AntiLink: %s | AntiLinkGC: %s\n"+
					"AntiToxic: %s | AntiSpam: %s\n"+
					"AntiSticker: %s | AntiMedia: %s\n"+
					"AntiDocument: %s | AntiVirtex: %s\n"+
					"AntiViewOnce: %s | AutoSticker: %s",
				info.Name, len(info.Participants), admins, info.Topic,
				onoff(g.Welcome), onoff(g.Goodbye),
				onoff(g.AntiLink), onoff(g.AntiLinkGC),
				onoff(g.AntiToxic), onoff(g.AntiSpam),
				onoff(g.AntiSticker), onoff(g.AntiMedia),
				onoff(g.AntiDocument), onoff(g.AntiVirtex),
				onoff(g.AntiViewOnce), onoff(g.AutoSticker))
			_, err = c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "listadmin", Category: "group", IsGroup: true, Description: "Daftar admin grup",
		Handler: func(c *bot.Context) error {
			info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
			if err != nil {
				return err
			}
			var mentions []string
			var lines []string
			for _, p := range info.Participants {
				if p.IsAdmin || p.IsSuperAdmin {
					mentions = append(mentions, p.JID.String())
					lines = append(lines, "👑 @"+p.JID.User)
				}
			}
			_, err = c.ReplyMentions("👑 *DAFTAR ADMIN GRUP*\n\n"+strings.Join(lines, "\n"), mentions)
			return err
		},
	})

	// Warn system
	r.Register(bot.Command{
		Name: "warn", Category: "group", IsGroup: true, IsAdmin: true, Description: "Beri peringatan ke member",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag atau balas pesan member.")
				return err
			}
			t := targets[0]
			var cnt, maxW int
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) {
				g.Warns[t.String()]++
				cnt = g.Warns[t.String()]
				maxW = g.MaxWarn
			})
			if cnt >= maxW && c.IsBotAdmin() {
				_, _ = c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, targets, whatsmeow.ParticipantChangeRemove)
				c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { delete(g.Warns, t.String()) })
				_, err := c.ReplyMentions(fmt.Sprintf("🚫 @%s mencapai batas peringatan (%d/%d) dan telah di-kick!", t.User, cnt, maxW), []string{t.String()})
				return err
			}
			_, err := c.ReplyMentions(fmt.Sprintf("⚠️ @%s mendapat peringatan! (%d/%d)", t.User, cnt, maxW), []string{t.String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "unwarn", Aliases: []string{"resetwarn"}, Category: "group", IsGroup: true, IsAdmin: true, Description: "Reset peringatan member",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag member.")
				return err
			}
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { delete(g.Warns, targets[0].String()) })
			_, err := c.ReplyMentions(fmt.Sprintf("✅ Peringatan @%s telah direset.", targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	// Mute / Unmute member
	r.Register(bot.Command{
		Name: "mute", Category: "group", IsGroup: true, IsAdmin: true, Description: "Mute member agar bot mengabaikannya",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag member.")
				return err
			}
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { g.MutedMembers[targets[0].String()] = true })
			_, err := c.ReplyMentions(fmt.Sprintf("🔇 @%s telah di-mute dari bot.", targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	r.Register(bot.Command{
		Name: "unmute", Category: "group", IsGroup: true, IsAdmin: true, Description: "Unmute member",
		Handler: func(c *bot.Context) error {
			targets := c.TargetJIDs()
			if len(targets) == 0 {
				_, err := c.Reply("❌ Tag member.")
				return err
			}
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { delete(g.MutedMembers, targets[0].String()) })
			_, err := c.ReplyMentions(fmt.Sprintf("🔊 @%s telah di-unmute.", targets[0].User), []string{targets[0].String()})
			return err
		},
	})

	// AFK
	r.Register(bot.Command{
		Name: "afk", Category: "group", Description: "Aktifkan status AFK (.afk alasan)",
		Handler: func(c *bot.Context) error {
			reason := c.Text
			if reason == "" {
				reason = "Tanpa alasan"
			}
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) {
				u.AFK = true
				u.AFKReason = reason
				u.AFKTime = time.Now().Unix()
			})
			_, err := c.Reply(fmt.Sprintf("💤 *%s* sekarang *AFK*.\nAlasan: _%s_", c.PushName, reason))
			return err
		},
	})

	// Absen
	r.Register(bot.Command{
		Name: "mulaiabsen", Category: "group", IsGroup: true, IsAdmin: true, Description: "Mulai sesi absen di grup",
		Handler: func(c *bot.Context) error {
			title := c.Text
			if title == "" {
				title = "Absen Harian"
			}
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) {
				g.AbsenActive = true
				g.AbsenTitle = title
				g.AbsenList = []string{}
			})
			_, err := c.Reply(fmt.Sprintf("📋 *ABSEN DIMULAI: %s*\nKetik *%sabsen* untuk hadir!", title, c.Prefix))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "absen", Category: "group", IsGroup: true, Description: "Isi daftar hadir absen grup",
		Handler: func(c *bot.Context) error {
			g := c.DB.GetGroup(c.Chat.String())
			if !g.AbsenActive {
				_, err := c.Reply("❌ Tidak ada sesi absen aktif. Admin bisa ketik `.mulaiabsen <judul>`.")
				return err
			}
			for _, id := range g.AbsenList {
				if id == c.SenderStr {
					_, err := c.Reply("✅ Kamu sudah absen sebelumnya!")
					return err
				}
			}
			c.DB.UpdateGroup(c.Chat.String(), func(gr *database.Group) {
				gr.AbsenList = append(gr.AbsenList, c.SenderStr)
			})
			_, err := c.Reply(fmt.Sprintf("✅ *%s* berhasil absen! (Total: %d)", c.PushName, len(g.AbsenList)+1))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "cekabsen", Category: "group", IsGroup: true, Description: "Lihat daftar hadir absen grup",
		Handler: func(c *bot.Context) error {
			g := c.DB.GetGroup(c.Chat.String())
			if !g.AbsenActive {
				_, err := c.Reply("❌ Tidak ada absen aktif.")
				return err
			}
			var b strings.Builder
			b.WriteString(fmt.Sprintf("📋 *DAFTAR HADIR: %s*\n\n", g.AbsenTitle))
			for i, jid := range g.AbsenList {
				b.WriteString(fmt.Sprintf("%d. @%s\n", i+1, strings.Split(jid, "@")[0]))
			}
			if len(g.AbsenList) == 0 {
				b.WriteString("_Belum ada yang absen._")
			}
			_, err := c.ReplyMentions(b.String(), g.AbsenList)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "hapusabsen", Category: "group", IsGroup: true, IsAdmin: true, Description: "Akhiri sesi absen grup",
		Handler: func(c *bot.Context) error {
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) {
				g.AbsenActive = false
				g.AbsenList = nil
			})
			_, err := c.Reply("🗑️ Sesi absen telah diakhiri.")
			return err
		},
	})

	// Protection toggles helper
	regToggle := func(name, desc string, setter func(g *database.Group, val bool)) {
		r.Register(bot.Command{
			Name: name, Category: "group", IsGroup: true, IsAdmin: true, Description: desc + " (on/off)",
			Handler: func(c *bot.Context) error {
				arg := strings.ToLower(c.Text)
				if arg != "on" && arg != "off" {
					_, err := c.Reply(fmt.Sprintf("Gunakan: *%s%s on* atau *%s%s off*", c.Prefix, name, c.Prefix, name))
					return err
				}
				val := arg == "on"
				c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { setter(g, val) })
				_, err := c.Reply(fmt.Sprintf("🛡️ *%s* sekarang *%s*.", strings.ToUpper(name), strings.ToUpper(arg)))
				return err
			},
		})
	}

	regToggle("antilink", "Toggle proteksi semua link", func(g *database.Group, v bool) { g.AntiLink = v })
	regToggle("antilinkgc", "Toggle proteksi link grup WA", func(g *database.Group, v bool) { g.AntiLinkGC = v })
	regToggle("antilinkkick", "Toggle auto-kick pelanggar antilink", func(g *database.Group, v bool) { g.AntiLinkKick = v })
	regToggle("antitoxic", "Toggle proteksi kata kasar", func(g *database.Group, v bool) { g.AntiToxic = v })
	regToggle("antispam", "Toggle proteksi spam pesan", func(g *database.Group, v bool) { g.AntiSpam = v })
	regToggle("antisticker", "Toggle hapus otomatis stiker", func(g *database.Group, v bool) { g.AntiSticker = v })
	regToggle("antimedia", "Toggle hapus otomatis gambar/video", func(g *database.Group, v bool) { g.AntiMedia = v })
	regToggle("antidocument", "Toggle hapus otomatis dokumen", func(g *database.Group, v bool) { g.AntiDocument = v })
	regToggle("antivirtex", "Toggle proteksi pesan panjang/virtex", func(g *database.Group, v bool) { g.AntiVirtex = v })
	regToggle("antiviewonce", "Toggle buka otomatis pesan 1x lihat", func(g *database.Group, v bool) { g.AntiViewOnce = v })
	regToggle("welcome", "Toggle pesan selamat datang", func(g *database.Group, v bool) { g.Welcome = v })
	regToggle("goodbye", "Toggle pesan perpisahan", func(g *database.Group, v bool) { g.Goodbye = v })
	regToggle("autosticker", "Toggle gambar otomatis jadi stiker", func(g *database.Group, v bool) { g.AutoSticker = v })
	regToggle("banchat", "Nonaktifkan bot di grup ini", func(g *database.Group, v bool) { g.Banned = v })

	r.Register(bot.Command{
		Name: "setwelcome", Category: "group", IsGroup: true, IsAdmin: true, Description: "Atur teks welcome (pakai %user% untuk mention)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.setwelcome Selamat datang @%user% di grup kami!`")
				return err
			}
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { g.WelcomeText = c.Text })
			_, err := c.Reply("✅ Teks welcome berhasil diatur!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "setgoodbye", Category: "group", IsGroup: true, IsAdmin: true, Description: "Atur teks goodbye (pakai %user%)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.setgoodbye Dadah @%user%!`")
				return err
			}
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { g.GoodbyeText = c.Text })
			_, err := c.Reply("✅ Teks goodbye berhasil diatur!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "addautoreply", Category: "group", IsGroup: true, IsAdmin: true, Description: "Tambah autoreply grup (.addautoreply pemicu|balasan)",
		Handler: func(c *bot.Context) error {
			parts := strings.SplitN(c.Text, "|", 2)
			if len(parts) < 2 {
				_, err := c.Reply("❌ Format: `.addautoreply halo|Halo juga!`")
				return err
			}
			k := strings.ToLower(strings.TrimSpace(parts[0]))
			v := strings.TrimSpace(parts[1])
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { g.AutoReplies[k] = v })
			_, err := c.Reply(fmt.Sprintf("✅ AutoReply ditambahkan: `%s` → `%s`", k, v))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "delautoreply", Category: "group", IsGroup: true, IsAdmin: true, Description: "Hapus autoreply grup",
		Handler: func(c *bot.Context) error {
			k := strings.ToLower(strings.TrimSpace(c.Text))
			c.DB.UpdateGroup(c.Chat.String(), func(g *database.Group) { delete(g.AutoReplies, k) })
			_, err := c.Reply(fmt.Sprintf("🗑️ AutoReply `%s` dihapus.", k))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "listautoreply", Category: "group", IsGroup: true, Description: "Lihat daftar autoreply grup",
		Handler: func(c *bot.Context) error {
			g := c.DB.GetGroup(c.Chat.String())
			if len(g.AutoReplies) == 0 {
				_, err := c.Reply("📭 Belum ada autoreply di grup ini.")
				return err
			}
			var lines []string
			for k, v := range g.AutoReplies {
				lines = append(lines, fmt.Sprintf("• `%s` → %s", k, v))
			}
			_, err := c.Reply("💬 *DAFTAR AUTOREPLY*\n\n" + strings.Join(lines, "\n"))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "del", Aliases: []string{"delete", "hapus"}, Category: "group", IsGroup: true, IsAdmin: true, IsBotAdmin: true,
		Description: "Hapus pesan yang dibalas",
		Handler: func(c *bot.Context) error {
			if c.Quoted == nil || c.Quoted.GetStanzaID() == "" {
				_, err := c.Reply("❌ Balas pesan yang ingin dihapus.")
				return err
			}
			part, _ := c.Client.Store.ID, c.Quoted.GetParticipant()
			_ = part
			sender := c.Sender
			if p := c.Quoted.GetParticipant(); p != "" {
				if parsed, err := c.Client.Store.LID, error(nil); err == nil {
					_ = parsed
				}
			}
			revoke := c.Client.BuildRevoke(c.Chat, sender, c.Quoted.GetStanzaID())
			_, err := c.Client.SendMessage(c.Ctx, c.Chat, revoke)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "addmeta",
		Aliases:     []string{"addmetaai", "addai", "delmeta", "delmetaai", "delai"},
		Category:    "group",
		IsGroup:     true,
		Description: "Tambahkan atau keluarkan Meta AI sebagai anggota grup",
		Handler: func(c *bot.Context) error {
			const metaAIJIDStr = "867051314767696@bot"
			statusHint := map[int]string{
				200: "Berhasil.",
				409: "Meta AI sudah ada di grup ini.",
				403: "Ditolak server status 403. Kemungkinan fitur ini belum aktif untuk akun bot atau grup tidak mengizinkan.",
				401: "Ditolak server status 401. Akun bot tidak memiliki izin menambahkan peserta ini.",
				404: "JID tidak ditemukan status 404.",
			}

			action := whatsmeow.ParticipantChangeAdd
			isRemove := strings.HasPrefix(strings.ToLower(c.Command), "del")
			if isRemove {
				action = whatsmeow.ParticipantChangeRemove
			}

			metaJID, err := types.ParseJID(metaAIJIDStr)
			if err != nil {
				return err
			}

			res, err := c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, []types.JID{metaJID}, action)
			if err != nil {
				_, rerr := c.Reply(fmt.Sprintf("Gagal: %v", err))
				return rerr
			}

			if len(res) > 0 {
				code := res[0].Error
				if code == 0 || code == 200 {
					if isRemove {
						_, err = c.Reply("Meta AI berhasil dikeluarkan dari grup.")
					} else {
						_, err = c.Reply("Meta AI berhasil ditambahkan ke grup.")
					}
					return err
				}
				if hint, ok := statusHint[code]; ok {
					_, err = c.Reply(hint)
					return err
				}
				_, err = c.Reply(fmt.Sprintf("Ditolak server, status: %d.", code))
				return err
			}

			if isRemove {
				_, err = c.Reply("Meta AI berhasil dikeluarkan dari grup.")
			} else {
				_, err = c.Reply("Meta AI berhasil ditambahkan ke grup.")
			}
			return err
		},
	})
}
