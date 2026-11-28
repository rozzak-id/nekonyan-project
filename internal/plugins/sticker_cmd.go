package plugins

import (
	"fmt"
	"net/url"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/media"
	"nekonyan-project/internal/util"
)

func registerSticker(r *bot.Router) {
	r.Register(bot.Command{
		Name:        "sticker",
		Aliases:     []string{"s", "stiker", "sgif"},
		Category:    "sticker",
		Cooldown:    3,
		Description: "Ubah gambar atau video menjadi stiker WhatsApp",
		Handler: func(c *bot.Context) error {
			data, kind, err := c.DownloadMedia()
			if err != nil {
				_, _ = c.Reply("❌ Kirim atau balas gambar/video dengan caption `.s`")
				return nil
			}
			c.React("⏳")
			pack, author := c.Cfg.Sticker.Packname, c.Cfg.Sticker.Author
			if parts := strings.SplitN(c.Text, "|", 2); len(parts) == 2 {
				pack = strings.TrimSpace(parts[0])
				author = strings.TrimSpace(parts[1])
			}
			var webp []byte
			if kind == "video" {
				webp, err = media.VideoToSticker(data, pack, author)
			} else {
				webp, err = media.ImageToSticker(data, pack, author)
			}
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendSticker(webp)
		},
	})

	r.Register(bot.Command{
		Name:        "swm",
		Aliases:     []string{"wm", "take", "colong"},
		Category:    "sticker",
		Cooldown:    3,
		Description: "Ubah watermark/packname stiker (.swm Pack|Author)",
		Handler: func(c *bot.Context) error {
			data, kind, err := c.DownloadMedia()
			if err != nil {
				_, _ = c.Reply("❌ Balas stiker atau gambar dengan `.swm Pack|Author`")
				return nil
			}
			pack, author := c.Cfg.Sticker.Packname, c.Cfg.Sticker.Author
			if parts := strings.SplitN(c.Text, "|", 2); len(parts) == 2 {
				pack = strings.TrimSpace(parts[0])
				author = strings.TrimSpace(parts[1])
			} else if c.Text != "" {
				pack = c.Text
			}
			var webp []byte
			if kind == "sticker" {
				webp = media.InjectWebPExif(data, pack, author)
			} else if kind == "video" {
				webp, err = media.VideoToSticker(data, pack, author)
			} else {
				webp, err = media.ImageToSticker(data, pack, author)
			}
			if err != nil {
				return err
			}
			return c.SendSticker(webp)
		},
	})

	r.Register(bot.Command{
		Name:        "toimg",
		Aliases:     []string{"toimage", "topng"},
		Category:    "sticker",
		Cooldown:    3,
		Description: "Ubah stiker menjadi gambar PNG",
		Handler: func(c *bot.Context) error {
			data, kind, err := c.DownloadMedia()
			if err != nil || kind != "sticker" {
				_, _ = c.Reply("❌ Balas sebuah stiker dengan `.toimg`")
				return nil
			}
			png, err := media.WebPToPNG(data)
			if err != nil {
				return err
			}
			return c.SendImage(png, "✅ Stiker berhasil diubah ke gambar!")
		},
	})

	r.Register(bot.Command{
		Name:        "brat",
		Category:    "sticker",
		Cooldown:    5,
		Description: "Buat stiker brat text (.brat teks kamu)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.brat halo dunia`")
				return err
			}
			c.React("⏳")
			img, status, err := util.HTTPGet("https://api.siputzx.my.id/api/m/brat?text="+url.QueryEscape(c.Text), nil)
			if err != nil || status != 200 || len(img) < 500 {
				return fmt.Errorf("gagal membuat stiker brat")
			}
			webp, err := media.ImageToSticker(img, c.Cfg.Sticker.Packname, c.Cfg.Sticker.Author)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendSticker(webp)
		},
	})

	r.Register(bot.Command{
		Name:        "qc",
		Aliases:     []string{"quotely"},
		Category:    "sticker",
		Cooldown:    5,
		Description: "Buat stiker quote chat (.qc teks)",
		Handler: func(c *bot.Context) error {
			txt := c.Text
			if txt == "" {
				txt = c.QuotedText()
			}
			if txt == "" {
				_, err := c.Reply("❌ Masukkan teks atau balas pesan. Contoh: `.qc halo`")
				return err
			}
			c.React("⏳")
			u := fmt.Sprintf("https://api.siputzx.my.id/api/m/qc?text=%s&name=%s&color=black",
				url.QueryEscape(txt), url.QueryEscape(c.PushName))
			img, status, err := util.HTTPGet(u, nil)
			if err != nil || status != 200 || len(img) < 500 {
				return fmt.Errorf("gagal membuat quote chat")
			}
			webp, err := media.ImageToSticker(img, c.Cfg.Sticker.Packname, c.Cfg.Sticker.Author)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendSticker(webp)
		},
	})

	r.Register(bot.Command{
		Name:        "smeme",
		Category:    "sticker",
		Cooldown:    5,
		Description: "Buat stiker meme (balas gambar: .smeme atas|bawah)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.smeme teks atas|teks bawah`")
				return err
			}
			parts := strings.SplitN(c.Text, "|", 2)
			top := url.PathEscape(strings.TrimSpace(parts[0]))
			bottom := "_"
			if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
				bottom = url.PathEscape(strings.TrimSpace(parts[1]))
			}
			img, status, err := util.HTTPGet(fmt.Sprintf("https://api.memegen.link/images/custom/%s/%s.png?background=https://i.imgflip.com/1bij.jpg", top, bottom), nil)
			if err != nil || status != 200 {
				return fmt.Errorf("gagal membuat meme")
			}
			webp, err := media.ImageToSticker(img, c.Cfg.Sticker.Packname, c.Cfg.Sticker.Author)
			if err != nil {
				return err
			}
			return c.SendSticker(webp)
		},
	})
}
