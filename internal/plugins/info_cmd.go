package plugins

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func registerInfo(r *bot.Router) {
	r.Register(bot.Command{
		Name: "gempa", Aliases: []string{"infogempa"}, Category: "info", Cooldown: 5,
		Description: "Info gempa bumi terbaru dari BMKG",
		Handler: func(c *bot.Context) error {
			var res struct {
				Infogempa struct {
					Gempa struct {
						Tanggal   string `json:"Tanggal"`
						Jam       string `json:"Jam"`
						Magnitude string `json:"Magnitude"`
						Kedalaman string `json:"Kedalaman"`
						Wilayah   string `json:"Wilayah"`
						Potensi   string `json:"Potensi"`
						Dirasakan string `json:"Dirasakan"`
						Shakemap  string `json:"Shakemap"`
					} `json:"gempa"`
				} `json:"Infogempa"`
			}
			if err := util.HTTPGetJSON("https://data.bmkg.go.id/DataMKG/TEWS/autogempa.json", &res, nil); err != nil {
				return err
			}
			g := res.Infogempa.Gempa
			txt := fmt.Sprintf(
				"🌋 *INFO GEMPA TERBARU (BMKG)*\n━━━━━━━━━━━━━━━━━━━━\n"+
					"• Tanggal: %s %s\n• Magnitudo: *%s*\n• Kedalaman: %s\n• Wilayah: %s\n• Potensi: %s\n• Dirasakan: %s",
				g.Tanggal, g.Jam, g.Magnitude, g.Kedalaman, g.Wilayah, g.Potensi, g.Dirasakan)
			if g.Shakemap != "" {
				if img, _, err := util.HTTPGet("https://data.bmkg.go.id/DataMKG/TEWS/"+g.Shakemap, nil); err == nil {
					return c.SendImage(img, txt)
				}
			}
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "cuaca", Aliases: []string{"weather"}, Category: "info", Cooldown: 5,
		Description: "Cek prakiraan cuaca kota (.cuaca Jakarta)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan nama kota. Contoh: `.cuaca Jakarta`")
				return err
			}
			body, _, err := util.HTTPGet("https://wttr.in/"+url.PathEscape(c.Text)+"?format=j1", nil)
			if err != nil {
				return err
			}
			_ = body
			var res struct {
				CurrentCondition []struct {
					TempC        string `json:"temp_C"`
					FeelsLikeC   string `json:"FeelsLikeC"`
					Humidity     string `json:"humidity"`
					WindspeedKm  string `json:"windspeedKmph"`
					WeatherDesc  []struct{ Value string `json:"value"` } `json:"weatherDesc"`
				} `json:"current_condition"`
			}
			if err := util.HTTPGetJSON("https://wttr.in/"+url.PathEscape(c.Text)+"?format=j1", &res, nil); err != nil || len(res.CurrentCondition) == 0 {
				return fmt.Errorf("kota tidak ditemukan")
			}
			cc := res.CurrentCondition[0]
			desc := "-"
			if len(cc.WeatherDesc) > 0 {
				desc = cc.WeatherDesc[0].Value
			}
			txt := fmt.Sprintf(
				"🌤️ *CUACA — %s*\n━━━━━━━━━━━━━━━━━━━━\n"+
					"• Kondisi: *%s*\n• Suhu: *%s°C* (Terasa %s°C)\n• Kelembaban: *%s%%*\n• Angin: *%s km/jam*",
				strings.ToUpper(c.Text), desc, cc.TempC, cc.FeelsLikeC, cc.Humidity, cc.WindspeedKm)
			_, err = c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "wikipedia", Aliases: []string{"wiki"}, Category: "info", Cooldown: 5,
		Description: "Cari ringkasan artikel Wikipedia Indonesia",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan kata kunci. Contoh: `.wiki Indonesia`")
				return err
			}
			var res struct {
				Title       string `json:"title"`
				Extract     string `json:"extract"`
				ContentURLs struct {
					Desktop struct{ Page string `json:"page"` } `json:"desktop"`
				} `json:"content_urls"`
			}
			u := "https://id.wikipedia.org/api/rest_v1/page/summary/" + url.PathEscape(strings.ReplaceAll(c.Text, " ", "_"))
			if err := util.HTTPGetJSON(u, &res, nil); err != nil || res.Extract == "" {
				return fmt.Errorf("artikel tidak ditemukan di Wikipedia")
			}
			txt := fmt.Sprintf("📚 *WIKIPEDIA: %s*\n\n%s\n\n🔗 %s", res.Title, res.Extract, res.ContentURLs.Desktop.Page)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "ipinfo", Aliases: []string{"cekip"}, Category: "info", Cooldown: 5,
		Description: "Lacak informasi alamat IP",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.ipinfo 8.8.8.8`")
				return err
			}
			var res struct {
				Status  string  `json:"status"`
				Country string  `json:"country"`
				Region  string  `json:"regionName"`
				City    string  `json:"city"`
				ISP     string  `json:"isp"`
				Org     string  `json:"org"`
				Query   string  `json:"query"`
				Lat     float64 `json:"lat"`
				Lon     float64 `json:"lon"`
			}
			if err := util.HTTPGetJSON("http://ip-api.com/json/"+url.PathEscape(c.Text), &res, nil); err != nil || res.Status != "success" {
				return fmt.Errorf("IP tidak valid atau tidak ditemukan")
			}
			txt := fmt.Sprintf(
				"🌐 *IP INFO — %s*\n• Negara: %s\n• Wilayah: %s, %s\n• ISP: %s\n• Org: %s\n• Koordinat: %.4f, %.4f",
				res.Query, res.Country, res.City, res.Region, res.ISP, res.Org, res.Lat, res.Lon)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "waktu", Aliases: []string{"jam", "clock"}, Category: "info",
		Description: "Tampilkan waktu WIB, WITA, WIT, dan UTC",
		Handler: func(c *bot.Context) error {
			now := time.Now().UTC()
			wib := now.Add(7 * time.Hour).Format("15:04:05 — 02 Jan 2006")
			wita := now.Add(8 * time.Hour).Format("15:04:05 — 02 Jan 2006")
			wit := now.Add(9 * time.Hour).Format("15:04:05 — 02 Jan 2006")
			txt := fmt.Sprintf("🕒 *WAKTU INDONESIA*\n\n• WIB  : `%s`\n• WITA : `%s`\n• WIT  : `%s`\n• UTC  : `%s`",
				wib, wita, wit, now.Format("15:04:05 — 02 Jan 2006"))
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "kurs", Aliases: []string{"ratekurs"}, Category: "info", Cooldown: 5,
		Description: "Cek kurs mata uang ke IDR (.kurs USD)",
		Handler: func(c *bot.Context) error {
			cur := strings.ToUpper(strings.TrimSpace(c.Text))
			if cur == "" {
				cur = "USD"
			}
			var res struct {
				Result string             `json:"result"`
				Rates  map[string]float64 `json:"rates"`
			}
			if err := util.HTTPGetJSON("https://open.er-api.com/v6/latest/"+cur, &res, nil); err != nil || res.Result != "success" {
				return fmt.Errorf("kode mata uang tidak valid (contoh: USD, EUR, JPY, MYR)")
			}
			idr := res.Rates["IDR"]
			_, err := c.Reply(fmt.Sprintf("💱 *KURS MATA UANG*\n\n1 *%s* = *Rp %.2f*", cur, idr))
			return err
		},
	})
}
