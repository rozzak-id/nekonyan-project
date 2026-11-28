package plugins

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
	whatsmeow "github.com/polymorfa/hypermeow"
	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

func registerTools(r *bot.Router) {
	r.Register(bot.Command{
		Name: "translate", Aliases: []string{"tr", "tl"}, Category: "tools", Cooldown: 3,
		Description: "Terjemahkan teks (.tr en Halo dunia)",
		Handler: func(c *bot.Context) error {
			if len(c.Args) < 2 {
				_, err := c.Reply("❌ Contoh: `.tr en Halo apa kabar?`")
				return err
			}
			lang := strings.ToLower(c.Args[0])
			txt := strings.TrimSpace(strings.TrimPrefix(c.Text, c.Args[0]))
			u := fmt.Sprintf("https://translate.googleapis.com/translate_a/single?client=gtx&sl=auto&tl=%s&dt=t&q=%s",
				url.QueryEscape(lang), url.QueryEscape(txt))
			var raw []any
			if err := util.HTTPGetJSON(u, &raw, nil); err != nil || len(raw) == 0 {
				return fmt.Errorf("gagal menerjemahkan teks")
			}
			var out strings.Builder
			if segs, ok := raw[0].([]any); ok {
				for _, seg := range segs {
					if arr, ok := seg.([]any); ok && len(arr) > 0 {
						if s, ok := arr[0].(string); ok {
							out.WriteString(s)
						}
					}
				}
			}
			_, err := c.Reply(fmt.Sprintf("🌐 *TRANSLATE (%s)*\n\n%s", strings.ToUpper(lang), out.String()))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "tts", Aliases: []string{"say"}, Category: "tools", Cooldown: 4,
		Description: "Ubah teks menjadi suara (.tts id Halo semuanya)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.tts id Halo nama saya Nekonyan`")
				return err
			}
			lang := "id"
			txt := c.Text
			if len(c.Args) >= 2 && len(c.Args[0]) == 2 {
				lang = strings.ToLower(c.Args[0])
				txt = strings.TrimSpace(strings.TrimPrefix(c.Text, c.Args[0]))
			}
			u := fmt.Sprintf("https://translate.google.com/translate_tts?ie=UTF-8&q=%s&tl=%s&client=tw-ob",
				url.QueryEscape(txt), url.QueryEscape(lang))
			audio, status, err := util.HTTPGet(u, nil)
			if err != nil || status != 200 || len(audio) < 100 {
				return fmt.Errorf("gagal membuat audio TTS")
			}
			return c.SendAudio(audio, false)
		},
	})

	r.Register(bot.Command{
		Name: "ssweb", Aliases: []string{"ss"}, Category: "tools", Cooldown: 5,
		Description: "Screenshot halaman website (.ssweb https://google.com)",
		Handler: func(c *bot.Context) error {
			if !strings.HasPrefix(c.Text, "http") {
				_, err := c.Reply("❌ Masukkan URL diawali http/https.")
				return err
			}
			c.React("⏳")
			img, status, err := util.HTTPGet("https://image.thum.io/get/width/1280/crop/800/noanimate/"+c.Text, nil)
			if err != nil || status != 200 {
				return fmt.Errorf("gagal mengambil screenshot website")
			}
			c.React("✅")
			return c.SendImage(img, "📸 Screenshot: "+c.Text)
		},
	})

	r.Register(bot.Command{
		Name: "rvo", Aliases: []string{"readviewonce"}, Category: "tools", Cooldown: 3,
		Description: "Buka pesan ViewOnce (1x lihat) yang dibalas",
		Handler: func(c *bot.Context) error {
			data, kind, err := c.DownloadMedia()
			if err != nil {
				_, _ = c.Reply("❌ Balas pesan ViewOnce (foto/video 1x lihat) dengan `.rvo`")
				return nil
			}
			switch kind {
			case "image":
				return c.SendImage(data, "👁️ *Read View Once*")
			case "video":
				return c.SendVideo(data, "👁️ *Read View Once*")
			case "audio":
				return c.SendAudio(data, false)
			default:
				_, err := c.Reply("❌ Media tidak didukung.")
				return err
			}
		},
	})

	r.Register(bot.Command{
		Name: "getpp", Aliases: []string{"pp"}, Category: "tools", Cooldown: 3,
		Description: "Ambil foto profil user (.getpp @user)",
		Handler: func(c *bot.Context) error {
			target := c.Sender
			if ts := c.TargetJIDs(); len(ts) > 0 {
				target = ts[0]
			}
			pic, err := c.Client.GetProfilePictureInfo(c.Ctx, target, &whatsmeow.GetProfilePictureParams{Preview: false})
			if err != nil || pic == nil || pic.URL == "" {
				_, _ = c.Reply("❌ Foto profil tidak tersedia atau privat.")
				return nil
			}
			img, _, err := util.HTTPGet(pic.URL, nil)
			if err != nil {
				return err
			}
			return c.SendImage(img, "🖼️ Foto profil @"+target.User)
		},
	})

	r.Register(bot.Command{
		Name: "calc", Aliases: []string{"hitung", "kalkulator"}, Category: "tools",
		Description: "Kalkulator cepat (.calc 25 * 4)",
		Handler: func(c *bot.Context) error {
			parts := strings.Fields(c.Text)
			if len(parts) != 3 {
				_, err := c.Reply("❌ Contoh: `.calc 25 * 4` (operator: +, -, *, /, ^, %)")
				return err
			}
			a, err1 := strconv.ParseFloat(parts[0], 64)
			b, err2 := strconv.ParseFloat(parts[2], 64)
			if err1 != nil || err2 != nil {
				_, err := c.Reply("❌ Angka tidak valid.")
				return err
			}
			var res float64
			switch parts[1] {
			case "+":
				res = a + b
			case "-":
				res = a - b
			case "*", "x":
				res = a * b
			case "/":
				if b == 0 {
					return fmt.Errorf("tidak bisa membagi dengan nol")
				}
				res = a / b
			case "^":
				res = math.Pow(a, b)
			case "%":
				res = math.Mod(a, b)
			default:
				return fmt.Errorf("operator tidak dikenal")
			}
			_, err := c.Reply(fmt.Sprintf("🧮 *Hasil:* `%s = %g`", c.Text, res))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "hash", Category: "tools", Description: "Generate hash MD5 & SHA256 dari teks",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan teks.")
				return err
			}
			m := md5.Sum([]byte(c.Text))
			s := sha256.Sum256([]byte(c.Text))
			_, err := c.Reply(fmt.Sprintf("🔐 *HASH RESULT*\n\n• MD5:\n`%s`\n\n• SHA256:\n`%s`",
				hex.EncodeToString(m[:]), hex.EncodeToString(s[:])))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "uuid", Category: "tools", Description: "Generate UUID v4 acak",
		Handler: func(c *bot.Context) error {
			_, err := c.Reply("🆔 `" + uuid.NewString() + "`")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "password", Aliases: []string{"genpass"}, Category: "tools", Description: "Generate password acak aman (.password 16)",
		Handler: func(c *bot.Context) error {
			length := 16
			if len(c.Args) > 0 {
				if n, err := strconv.Atoi(c.Args[0]); err == nil && n >= 6 && n <= 64 {
					length = n
				}
			}
			const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
			b := make([]byte, length)
			_, _ = rand.Read(b)
			for i := range b {
				b[i] = chars[int(b[i])%len(chars)]
			}
			_, err := c.Reply("🔑 *Password Acak:*\n`" + string(b) + "`")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "dns", Category: "tools", Cooldown: 3, Description: "Lookup DNS domain (.dns google.com)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.dns google.com`")
				return err
			}
			ips, err := net.LookupHost(c.Text)
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("🌐 *DNS Lookup: %s*\n\n• %s", c.Text, strings.Join(ips, "\n• ")))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "fetch", Aliases: []string{"get"}, Category: "tools", Cooldown: 5, Description: "Ambil response mentah dari URL",
		Handler: func(c *bot.Context) error {
			if !strings.HasPrefix(c.Text, "http") {
				_, err := c.Reply("❌ Masukkan URL valid.")
				return err
			}
			body, status, err := util.HTTPGet(c.Text, nil)
			if err != nil {
				return err
			}
			_, err = c.Reply(fmt.Sprintf("📡 *HTTP %d*\n```%s```", status, util.Truncate(string(body), 3000)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "jsonfmt", Category: "tools", Description: "Format/rapikan teks JSON",
		Handler: func(c *bot.Context) error {
			var v any
			if err := json.Unmarshal([]byte(c.Text), &v); err != nil {
				return fmt.Errorf("JSON tidak valid: %v", err)
			}
			pretty, _ := json.MarshalIndent(v, "", "  ")
			_, err := c.Reply("```json\n" + util.Truncate(string(pretty), 3500) + "\n```")
			return err
		},
	})

	// Personal Notes
	r.Register(bot.Command{
		Name: "addnote", Category: "tools", Description: "Simpan catatan pribadi (.addnote judul|isi)",
		Handler: func(c *bot.Context) error {
			parts := strings.SplitN(c.Text, "|", 2)
			if len(parts) < 2 {
				_, err := c.Reply("❌ Format: `.addnote judul|isi catatan`")
				return err
			}
			k := strings.TrimSpace(parts[0])
			v := strings.TrimSpace(parts[1])
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) { u.Notes[k] = v })
			_, err := c.Reply("📝 Catatan *" + k + "* tersimpan!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "listnote", Aliases: []string{"notes"}, Category: "tools", Description: "Lihat semua catatan pribadi",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if len(u.Notes) == 0 {
				_, err := c.Reply("📭 Kamu belum punya catatan.")
				return err
			}
			var lines []string
			for k, v := range u.Notes {
				lines = append(lines, fmt.Sprintf("• *%s*: %s", k, v))
			}
			_, err := c.Reply("📝 *CATATAN PRIBADI*\n\n" + strings.Join(lines, "\n"))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "delnote", Category: "tools", Description: "Hapus catatan pribadi (.delnote judul)",
		Handler: func(c *bot.Context) error {
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) { delete(u.Notes, strings.TrimSpace(c.Text)) })
			_, err := c.Reply("🗑️ Catatan dihapus.")
			return err
		},
	})
}
