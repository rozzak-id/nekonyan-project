package plugins

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/media"
	"nekonyan-project/internal/util"
)

func registerConvert(r *bot.Router) {
	// Audio FX commands via FFmpeg
	fxList := []struct {
		name string
		desc string
	}{
		{"bass", "Efek bass boost pada audio"},
		{"blown", "Efek blown/distorsi pada audio"},
		{"deep", "Efek suara berat/deep pada audio"},
		{"earrape", "Efek earrape keras pada audio"},
		{"fast", "Percepat tempo audio"},
		{"fat", "Efek audio tebal/fat"},
		{"nightcore", "Efek nightcore pada audio"},
		{"reverse", "Putar balik audio"},
		{"robot", "Efek suara robot pada audio"},
		{"slow", "Perlambat tempo audio"},
		{"squirrel", "Efek suara tupai/chipmunk"},
	}

	for _, fx := range fxList {
		effect := fx.name
		r.Register(bot.Command{
			Name:        effect,
			Category:    "convert",
			Cooldown:    5,
			Description: fx.desc + " (balas audio/VN)",
			Handler: func(c *bot.Context) error {
				data, kind, err := c.DownloadMedia()
				if err != nil || (kind != "audio" && kind != "video") {
					_, _ = c.Reply("❌ Balas audio/VN atau video untuk menerapkan efek *" + effect + "*.")
					return nil
				}
				c.React("⏳")
				out, err := media.AudioEffect(data, effect)
				if err != nil {
					return err
				}
				c.React("✅")
				return c.SendAudio(out, false)
			},
		})
	}

	r.Register(bot.Command{
		Name: "tomp3", Aliases: []string{"toaudio"}, Category: "convert", Cooldown: 5,
		Description: "Ekstrak/konversi video menjadi audio MP3",
		Handler: func(c *bot.Context) error {
			data, kind, err := c.DownloadMedia()
			if err != nil || (kind != "video" && kind != "audio") {
				_, _ = c.Reply("❌ Balas video/audio dengan `.tomp3`")
				return nil
			}
			c.React("⏳")
			out, err := media.ToMP3(data)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendAudio(out, false)
		},
	})

	r.Register(bot.Command{
		Name: "tovn", Aliases: []string{"toptt"}, Category: "convert", Cooldown: 5,
		Description: "Konversi audio/video menjadi Voice Note (PTT)",
		Handler: func(c *bot.Context) error {
			data, kind, err := c.DownloadMedia()
			if err != nil || (kind != "video" && kind != "audio") {
				_, _ = c.Reply("❌ Balas audio/video dengan `.tovn`")
				return nil
			}
			c.React("⏳")
			out, err := media.ToOpusPTT(data)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendAudio(out, true)
		},
	})

	r.Register(bot.Command{
		Name: "shorturl", Aliases: []string{"tinyurl", "short"}, Category: "convert", Cooldown: 3,
		Description: "Perpendek URL menggunakan TinyURL",
		Handler: func(c *bot.Context) error {
			if !strings.HasPrefix(c.Text, "http") {
				_, err := c.Reply("❌ Masukkan URL valid (diawali http/https).")
				return err
			}
			body, status, err := util.HTTPGet("https://tinyurl.com/api-create.php?url="+url.QueryEscape(c.Text), nil)
			if err != nil || status != 200 {
				return fmt.Errorf("gagal memperpendek URL")
			}
			_, err = c.Reply("🔗 *Short URL:*\n" + strings.TrimSpace(string(body)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "qr", Aliases: []string{"qrcode"}, Category: "convert", Cooldown: 3,
		Description: "Generate gambar QR Code dari teks/URL",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan teks/URL. Contoh: `.qr https://nekonyan.project`")
				return err
			}
			img, status, err := util.HTTPGet("https://api.qrserver.com/v1/create-qr-code/?size=512x512&data="+url.QueryEscape(c.Text), nil)
			if err != nil || status != 200 {
				return fmt.Errorf("gagal membuat QR code")
			}
			return c.SendImage(img, "📱 QR Code untuk:\n"+c.Text)
		},
	})

	r.Register(bot.Command{
		Name: "base64", Category: "convert", Description: "Encode/decode Base64 (.base64 enc/dec teks)",
		Handler: func(c *bot.Context) error {
			if len(c.Args) < 2 {
				_, err := c.Reply("❌ Contoh: `.base64 enc halo` atau `.base64 dec aGFsbw==`")
				return err
			}
			mode := strings.ToLower(c.Args[0])
			payload := strings.TrimSpace(strings.TrimPrefix(c.Text, c.Args[0]))
			if mode == "enc" || mode == "encode" {
				_, err := c.Reply("🔐 *Base64 Encoded:*\n`" + base64.StdEncoding.EncodeToString([]byte(payload)) + "`")
				return err
			}
			dec, err := base64.StdEncoding.DecodeString(payload)
			if err != nil {
				return fmt.Errorf("base64 tidak valid")
			}
			_, err = c.Reply("🔓 *Base64 Decoded:*\n`" + string(dec) + "`")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "hex", Category: "convert", Description: "Encode/decode Hex (.hex enc/dec teks)",
		Handler: func(c *bot.Context) error {
			if len(c.Args) < 2 {
				_, err := c.Reply("❌ Contoh: `.hex enc halo`")
				return err
			}
			mode := strings.ToLower(c.Args[0])
			payload := strings.TrimSpace(strings.TrimPrefix(c.Text, c.Args[0]))
			if mode == "enc" || mode == "encode" {
				_, err := c.Reply("🔐 *Hex:*\n`" + hex.EncodeToString([]byte(payload)) + "`")
				return err
			}
			dec, err := hex.DecodeString(payload)
			if err != nil {
				return fmt.Errorf("hex tidak valid")
			}
			_, err = c.Reply("🔓 *Decoded:*\n`" + string(dec) + "`")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "binary", Category: "convert", Description: "Ubah teks ke kode biner",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan teks.")
				return err
			}
			var parts []string
			for _, b := range []byte(c.Text) {
				parts = append(parts, fmt.Sprintf("%08b", b))
			}
			_, err := c.Reply("💻 *Binary:*\n`" + strings.Join(parts, " ") + "`")
			return err
		},
	})
}
