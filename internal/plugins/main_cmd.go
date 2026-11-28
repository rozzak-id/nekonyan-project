package plugins

import (
	"fmt"
	"runtime"
	"strings"
	"time"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

type menuSection struct {
	Title string
	Cmds  []string
}

func formatMenuBox(sections []menuSection, p string) string {
	var blocks []string
	for _, s := range sections {
		var b strings.Builder
		b.WriteString(fmt.Sprintf("╭─「 *%s* 」\n", s.Title))
		for _, cmd := range s.Cmds {
			b.WriteString(fmt.Sprintf("│ ◦ %s%s\n", p, cmd))
		}
		b.WriteString("╰────────────────")
		blocks = append(blocks, b.String())
	}
	return strings.Join(blocks, "\n\n")
}

func registerMain(r *bot.Router) {
	// Interactive Button Test / Demo
	r.Register(bot.Command{
		Name:        "button",
		Aliases:     []string{"btn", "tombol", "testbtn"},
		Category:    "main",
		Description: "Contoh pengiriman kartu tombol interaktif dengan thumbnail lokasi",
		Handler: func(c *bot.Context) error {
			p := c.Prefix
			botLabel := c.Cfg.Bot.Name
			body := c.Text
			if body == "" {
				body = "> Silakan pilih aksi yang ingin dijalankan di bawah ini:"
			}
			mb := bot.NewMenuButton(c).
				SetTitle(strings.ToUpper(botLabel)).
				SetSubtitle("Katalog Layanan dan Fitur Bot").
				SetBody(body).
				SetFooter("© " + botLabel).
				UseDefaultThumb().
				AddListButton("MENU", []bot.ListSection{
					{
						Title: botLabel,
						Rows: []bot.ListRow{
							{Title: "Menu", ID: p + "menu"},
							{Title: "Tools", ID: p + "menu tools"},
							{Title: "Grup", ID: p + "menu grup"},
							{Title: "Hiburan", ID: p + "menu hiburan"},
							{Title: "Game", ID: p + "menu game"},
						},
					},
				})
			return mb.Send()
		},
	})

	// Organized Interactive Menu (NO emojis, NO parentheses, box format, gray © Nekonyan Project footer)
	r.Register(bot.Command{
		Name:        "menu",
		Aliases:     []string{"help", "start", "bantuan", "commands", "m", "menutools", "menugrup", "menuhiburan", "menugame", "menuinfo", "menuowner"},
		Category:    "main",
		Description: "Menampilkan katalog menu terorganisir per kategori",
		Usage:       ".menu [kategori]",
		Handler: func(c *bot.Context) error {
			p := c.Prefix
			botLabel := c.Cfg.Bot.Name
			uptime := util.FormatDuration(time.Since(c.Engine.StartTime))

			catQuery := ""
			if len(c.Args) > 0 {
				catQuery = strings.ToLower(c.Args[0])
			} else if strings.HasPrefix(c.Command, "menu") && len(c.Command) > 4 {
				catQuery = strings.TrimPrefix(c.Command, "menu")
			}

			categoryMenus := map[string]struct {
				Title    string
				Sections []menuSection
			}{
				"tools": {
					Title: "TOOLS",
					Sections: []menuSection{
						{Title: "AI", Cmds: []string{"ai", "gpt4o", "gemini", "qwen", "muslimai", "matematika", "quillbot", "simi", "txt2img", "addmeta", "delmeta"}},
						{Title: "DOWNLOADER", Cmds: []string{"tiktok", "ttmp3", "instagram", "ytmp3", "ytmp4", "githubdl"}},
						{Title: "MAKER & STICKER", Cmds: []string{"s", "swm", "toimg", "brat", "qc", "smeme", "rvo", "getpp"}},
						{Title: "CONVERT & AUDIO", Cmds: []string{"tomp3", "tovn", "bass", "nightcore", "slow", "fast", "robot", "reverse", "earrape", "deep", "squirrel", "shorturl", "qr", "base64", "hex", "binary"}},
						{Title: "DEV & SEARCH", Cmds: []string{"translate", "tts", "ssweb", "calc", "hash", "uuid", "password", "dns", "fetch", "jsonfmt", "cekoperator", "addnote", "listnote", "delnote", "github", "npm", "lirik", "itunes", "ghstalk", "npmstalk"}},
					},
				},
				"grup": {
					Title: "GRUP",
					Sections: []menuSection{
						{Title: "PENGATURAN", Cmds: []string{"group open", "group close", "setnamegc", "setdesc", "linkgc", "revoke", "infogc", "listadmin", "banchat"}},
						{Title: "MODERASI", Cmds: []string{"add", "kick", "promote", "demote", "warn", "unwarn", "mute", "unmute", "del", "welcome", "goodbye", "setwelcome", "setgoodbye"}},
						{Title: "PROTEKSI", Cmds: []string{"antilink", "antilinkgc", "antilinkkick", "antitoxic", "antispam", "antisticker", "antimedia", "antidocument", "antivirtex", "antiviewonce", "autosticker"}},
						{Title: "TAG & LAINNYA", Cmds: []string{"tagall", "hidetag", "afk", "mulaiabsen", "absen", "cekabsen", "hapusabsen", "addautoreply", "delautoreply", "listautoreply", "addmeta", "delmeta"}},
					},
				},
				"hiburan": {
					Title: "HIBURAN",
					Sections: []menuSection{
						{Title: "FUN", Cmds: []string{"apakah", "kapankah", "bisakah", "haruskah", "bagaimana", "berapa", "dimana", "siapa", "mengapa", "akankah", "rate", "cekkhodam", "soulmatch", "truth", "dare", "tod", "bucin", "quotes", "jokes", "fakta", "tembak", "terima", "tolak", "putus"}},
						{Title: "MENFESS", Cmds: []string{"menfess", "balas", "cekmenfess", "tolakmenfess", "tarikmenfess", "ungkapmenfess", "samaranmenfess", "blokmenfess"}},
						{Title: "ROLEPLAY", Cmds: []string{"bite", "bonk", "cuddle", "bully", "highfive", "handhold", "glomp", "lick", "yeet", "kill", "rpmood", "rpprofile"}},
						{Title: "CEK", Cmds: []string{"cekcantik", "cekganteng", "cekbucin", "cekwibu", "cekgacha", "cekjodoh", "cekhoki", "cekjomblo", "cekkaya", "cekpintar", "ceksetia", "cekowner", "cekprem", "cekpartner"}},
						{Title: "ISLAMIC & PRIMBON", Cmds: []string{"jadwalsholat", "alquran", "doaharian", "zodiak", "artinama", "artimimpi"}},
						{Title: "ANIME & RANDOM", Cmds: []string{"waifu", "neko", "shinobu", "megumin", "hug", "kiss", "pat", "slap", "wink", "poke", "dance", "topanime", "anime", "kucing", "anjing", "meme"}},
					},
				},
				"game": {
					Title: "GAME & RPG",
					Sections: []menuSection{
						{Title: "GAME INTERAKTIF", Cmds: []string{"tebakkata", "caklontong", "asahotak", "susunkata", "tebakbendera", "tebakemoji", "tebakkimia", "tebakkalimat", "math", "blackjack", "hint", "nyerah", "slot", "suit", "tebakangka"}},
						{Title: "RPG", Cmds: []string{"rpg", "tas", "adventure", "hunt", "mining", "fishing", "work", "heal", "shop", "buy", "sell", "deposit", "withdraw", "rob"}},
						{Title: "CLAN", Cmds: []string{"clancreate", "claninfo", "clanjoin", "clanleave", "clanwar", "clanleaderboard"}},
					},
				},
				"info": {
					Title: "INFO & USER",
					Sections: []menuSection{
						{Title: "UTAMA", Cmds: []string{"menu", "allmenu", "carifitur", "button", "ping", "runtime", "owner", "donasi", "rules", "totalfitur", "sc", "listprem"}},
						{Title: "INFO & SALURAN", Cmds: []string{"gempa", "cuaca", "wikipedia", "ipinfo", "waktu", "kurs", "chinfo"}},
						{Title: "USER & EKONOMI", Cmds: []string{"profile", "daftar", "unreg", "ceksn", "setbirthday", "birthdaylist", "daily", "weekly", "monthly", "leaderboard", "toplevel", "transfer", "buyenergi"}},
					},
				},
				"owner": {
					Title: "OWNER",
					Sections: []menuSection{
						{Title: "SISTEM", Cmds: []string{"self", "public", "setprefix", "setbotname", "setbio", "read on", "read off", "autotyping", "anticall", "backup", "exec"}},
						{Title: "MANAJEMEN", Cmds: []string{"addowner", "delowner", "listowner", "addprem", "delprem", "ban", "unban", "listban", "addkoin", "addenergi", "resetlimit", "bcgc", "join", "leave", "block", "unblock"}},
						{Title: "JPM & PUSHKONTAK", Cmds: []string{"jpm", "jpmht", "jpmstatus", "blacklistjpm", "pushkontak", "savekontak", "setjeda", "stoppush"}},
						{Title: "CHANNEL & VERCEL", Cmds: []string{"chinfo", "chfollow", "chunfollow", "chmute", "chunmute", "chcreate", "chpost", "setvercel", "vlist", "vinfo", "vdeployments", "vdomain", "vdelete"}},
					},
				},
			}

			// Sub-menu per kategori
			if catQuery != "" {
				if catQuery == "owner" && !c.IsOwner() {
					_, err := c.Reply(c.Cfg.Messages.OwnerOnly)
					return err
				}
				if sel, ok := categoryMenus[catQuery]; ok {
					catText := formatMenuBox(sel.Sections, p)
					mb := bot.NewMenuButton(c).
						SetTitle(sel.Title).
						SetSubtitle(botLabel).
						SetBody(catText).
						SetFooter("© " + botLabel).
						UseDefaultThumb().
						AddButton("MENU", p+"menu")
					return mb.Send()
				}
				// Fallback to raw category lookup if user typed a specific internal category like .menu cek
				cmds := r.CommandsByCategory(catQuery)
				if len(cmds) > 0 {
					var names []string
					for _, cmd := range cmds {
						names = append(names, cmd.Name)
					}
					catText := formatMenuBox([]menuSection{{Title: strings.ToUpper(catQuery), Cmds: names}}, p)
					mb := bot.NewMenuButton(c).
						SetTitle(strings.ToUpper(catQuery)).
						SetSubtitle(botLabel).
						SetBody(catText).
						SetFooter("© " + botLabel).
						UseDefaultThumb().
						AddButton("MENU", p+"menu")
					return mb.Send()
				}
			}

			// Menu Utama -> Location Thumbnail + 1 tombol MENU list
			rows := []bot.ListRow{
				{Title: "Tools", ID: p + "menu tools"},
				{Title: "Grup", ID: p + "menu grup"},
				{Title: "Hiburan", ID: p + "menu hiburan"},
				{Title: "Game", ID: p + "menu game"},
				{Title: "Info", ID: p + "menu info"},
			}
			if c.IsOwner() {
				rows = append(rows, bot.ListRow{Title: "Owner", ID: p + "menu owner"})
			}

			bodyText := fmt.Sprintf(
				"Halo *%s*\n\n"+
					"• Owner: *%s*\n"+
					"• Uptime: *%s*\n"+
					"• Total Fitur: *%d*",
				c.PushName, c.Cfg.Owner.Name, uptime, r.TotalCommands(),
			)

			mb := bot.NewMenuButton(c).
				SetTitle(strings.ToUpper(botLabel)).
				SetSubtitle("Katalog Menu Bot").
				SetBody(bodyText).
				SetFooter("© " + botLabel).
				UseDefaultThumb().
				AddListButton("MENU", []bot.ListSection{
					{
						Title: botLabel,
						Rows:  rows,
					},
				}).
				AddButton("INFO BOT", p+"totalfitur")

			return mb.Send()
		},
	})

	r.Register(bot.Command{
		Name:        "allmenu",
		Aliases:     []string{"listmenu", "semuamenu"},
		Category:    "main",
		Description: "Menampilkan seluruh daftar command",
		Handler: func(c *bot.Context) error {
			p := c.Prefix
			var sections []menuSection
			for _, cat := range r.Categories() {
				cmds := r.CommandsByCategory(cat)
				var names []string
				for _, cmd := range cmds {
					names = append(names, cmd.Name)
				}
				sections = append(sections, menuSection{
					Title: strings.ToUpper(cat),
					Cmds:  names,
				})
			}
			body := formatMenuBox(sections, p)
			mb := bot.NewMenuButton(c).
				SetTitle("ALL MENU").
				SetSubtitle(c.Cfg.Bot.Name).
				SetBody(body).
				SetFooter("© " + c.Cfg.Bot.Name).
				UseDefaultThumb().
				AddButton("MENU", p+"menu")
			return mb.Send()
		},
	})

	r.Register(bot.Command{
		Name:        "ping",
		Aliases:     []string{"p", "speed", "test"},
		Category:    "main",
		Description: "Cek kecepatan respon dan status server bot",
		Handler: func(c *bot.Context) error {
			start := time.Now()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			latency := time.Since(start).Milliseconds()
			txt := fmt.Sprintf(
				"PONG — *%s*\n\n"+
					"• Respon: *%d ms*\n"+
					"• Uptime: *%s*\n"+
					"• RAM Alloc: *%.2f MB*\n"+
					"• Goroutines: *%d*\n"+
					"• OS/Arch: *%s/%s*\n"+
					"• Engine: *HyperMeow Go %s*",
				c.Cfg.Bot.Name,
				latency,
				util.FormatDuration(time.Since(c.Engine.StartTime)),
				float64(m.Alloc)/1024/1024,
				runtime.NumGoroutine(),
				runtime.GOOS, runtime.GOARCH,
				runtime.Version(),
			)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "runtime",
		Aliases:     []string{"uptime"},
		Category:    "main",
		Description: "Menampilkan lama waktu bot aktif",
		Handler: func(c *bot.Context) error {
			_, err := c.Reply(fmt.Sprintf("*%s* telah aktif selama *%s*", c.Cfg.Bot.Name, util.FormatDuration(time.Since(c.Engine.StartTime))))
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "owner",
		Aliases:     []string{"creator", "dev"},
		Category:    "main",
		Description: "Menampilkan kontak owner bot",
		Handler: func(c *bot.Context) error {
			var nums []string
			for _, n := range c.Cfg.Owner.Numbers {
				nums = append(nums, "https://wa.me/"+n)
			}
			txt := fmt.Sprintf("*OWNER %s*\n\n• Nama: *%s*\n• Developer: *%s*\n• Kontak:\n%s",
				strings.ToUpper(c.Cfg.Bot.Name), c.Cfg.Owner.Name, c.Cfg.Bot.Developer, strings.Join(nums, "\n"))
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "donasi",
		Aliases:     []string{"donate", "support"},
		Category:    "main",
		Description: "Informasi donasi untuk mendukung bot",
		Handler: func(c *bot.Context) error {
			d := c.Cfg.Donasi
			txt := fmt.Sprintf("*DONASI — %s*\n\n• DANA: `%s`\n• GoPay: `%s`\n• OVO: `%s`\n• Saweria: %s",
				c.Cfg.Bot.Name, d.Dana, d.Gopay, d.Ovo, d.Saweria)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "rules",
		Aliases:     []string{"aturan", "snk"},
		Category:    "main",
		Description: "Menampilkan peraturan penggunaan bot",
		Handler: func(c *bot.Context) error {
			txt := fmt.Sprintf(
				"*PERATURAN %s*\n\n"+
					"1. Dilarang spam command bot.\n"+
					"2. Dilarang menelepon nomor bot.\n"+
					"3. Dilarang menyalahgunakan fitur untuk hal melanggar hukum.\n"+
					"4. Gunakan fitur sewajarnya dan hormati sesama pengguna.\n"+
					"5. Pelanggaran dapat mengakibatkan BAN permanen.",
				strings.ToUpper(c.Cfg.Bot.Name))
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "totalfitur",
		Aliases:     []string{"fitur", "botinfo", "statusbot"},
		Category:    "main",
		Description: "Menampilkan statistik dan total fitur bot",
		Handler: func(c *bot.Context) error {
			users, groups, clans, hits := c.DB.GetStats()
			txt := fmt.Sprintf(
				"*STATISTIK %s*\n\n"+
					"• Total Command: *%d*\n"+
					"• Total Kategori: *%d*\n"+
					"• Total User: *%d*\n"+
					"• Total Grup: *%d*\n"+
					"• Total Clan: *%d*\n"+
					"• Total Hit: *%d*\n"+
					"• Mode: *%s*\n"+
					"• Prefix: `%s`",
				strings.ToUpper(c.Cfg.Bot.Name), r.TotalCommands(), len(r.Categories()), users, groups, clans, hits, c.Cfg.GetMode(), c.Cfg.GetPrefix())
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "sc",
		Aliases:     []string{"script", "source"},
		Category:    "main",
		Description: "Info engine dan teknologi bot",
		Handler: func(c *bot.Context) error {
			txt := fmt.Sprintf("*%s*\n\n• Bahasa: *Go %s*\n• WA Library: *github.com/polymorfa/hypermeow*\n• Database: *SQLite Pure-Go + JSON Store*\n• Versi: *%s*",
				c.Cfg.Bot.Name, runtime.Version(), c.Cfg.Bot.Version)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "listprem",
		Aliases:     []string{"premiumlist"},
		Category:    "main",
		Description: "Daftar member premium",
		Handler: func(c *bot.Context) error {
			var lines []string
			for _, u := range c.DB.AllUsers() {
				if u.Premium {
					exp := "Permanen"
					if u.PremiumUntil > 0 {
						exp = time.Unix(u.PremiumUntil, 0).Format("02 Jan 2006")
					}
					lines = append(lines, fmt.Sprintf("• %s - %s - s/d %s", u.Name, strings.Split(u.JID, "@")[0], exp))
				}
			}
			if len(lines) == 0 {
				_, err := c.Reply("Belum ada user Premium.")
				return err
			}
			_, err := c.Reply("*DAFTAR USER PREMIUM*\n\n" + strings.Join(lines, "\n"))
			return err
		},
	})
}
