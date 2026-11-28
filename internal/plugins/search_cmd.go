package plugins

import (
	"fmt"
	"net/url"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func registerSearch(r *bot.Router) {
	r.Register(bot.Command{
		Name: "github", Aliases: []string{"ghsearch"}, Category: "search", Cooldown: 4,
		Description: "Cari repository di GitHub (.github hypermeow)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.github hypermeow`")
				return err
			}
			var res struct {
				Items []struct {
					FullName    string `json:"full_name"`
					Description string `json:"description"`
					Stars       int    `json:"stargazers_count"`
					Language    string `json:"language"`
					HTMLURL     string `json:"html_url"`
				} `json:"items"`
			}
			if err := util.HTTPGetJSON("https://api.github.com/search/repositories?q="+url.QueryEscape(c.Text)+"&per_page=5", &res, nil); err != nil || len(res.Items) == 0 {
				return fmt.Errorf("repository tidak ditemukan")
			}
			var b strings.Builder
			b.WriteString(fmt.Sprintf("🐙 *GITHUB SEARCH: %s*\n━━━━━━━━━━━━━━━━━━━━\n", c.Text))
			for i, it := range res.Items {
				b.WriteString(fmt.Sprintf("%d. *%s* ⭐ %d (%s)\n_%s_\n🔗 %s\n\n", i+1, it.FullName, it.Stars, it.Language, util.Truncate(it.Description, 100), it.HTMLURL))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name: "npm", Aliases: []string{"npmsearch"}, Category: "search", Cooldown: 4,
		Description: "Cari package di NPM Registry (.npm axios)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.npm axios`")
				return err
			}
			var res struct {
				Objects []struct {
					Package struct {
						Name        string `json:"name"`
						Version     string `json:"version"`
						Description string `json:"description"`
						Links       struct{ NPM string `json:"npm"` } `json:"links"`
					} `json:"package"`
				} `json:"objects"`
			}
			if err := util.HTTPGetJSON("https://registry.npmjs.org/-/v1/search?text="+url.QueryEscape(c.Text)+"&size=5", &res, nil); err != nil || len(res.Objects) == 0 {
				return fmt.Errorf("package tidak ditemukan")
			}
			var b strings.Builder
			b.WriteString(fmt.Sprintf("📦 *NPM SEARCH: %s*\n━━━━━━━━━━━━━━━━━━━━\n", c.Text))
			for i, o := range res.Objects {
				p := o.Package
				b.WriteString(fmt.Sprintf("%d. *%s* `v%s`\n_%s_\n🔗 %s\n\n", i+1, p.Name, p.Version, util.Truncate(p.Description, 100), p.Links.NPM))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name: "lirik", Aliases: []string{"lyrics"}, Category: "search", Cooldown: 4,
		Description: "Cari lirik lagu (.lirik Coldplay Yellow)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.lirik Coldplay Yellow`")
				return err
			}
			var res []struct {
				TrackName   string `json:"trackName"`
				ArtistName  string `json:"artistName"`
				PlainLyrics string `json:"plainLyrics"`
			}
			if err := util.HTTPGetJSON("https://lrclib.net/api/search?q="+url.QueryEscape(c.Text), &res, nil); err != nil || len(res) == 0 {
				return fmt.Errorf("lirik lagu tidak ditemukan")
			}
			song := res[0]
			txt := fmt.Sprintf("🎵 *%s — %s*\n━━━━━━━━━━━━━━━━━━━━\n\n%s", song.TrackName, song.ArtistName, util.Truncate(song.PlainLyrics, 3500))
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "itunes", Aliases: []string{"musicsearch", "carilagu"}, Category: "search", Cooldown: 4,
		Description: "Cari info & preview lagu (.itunes YOASOBI Idol)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.itunes YOASOBI Idol`")
				return err
			}
			var res struct {
				Results []struct {
					TrackName  string `json:"trackName"`
					ArtistName string `json:"artistName"`
					AlbumName  string `json:"collectionName"`
					PreviewURL string `json:"previewUrl"`
				} `json:"results"`
			}
			if err := util.HTTPGetJSON("https://itunes.apple.com/search?term="+url.QueryEscape(c.Text)+"&media=music&limit=5", &res, nil); err != nil || len(res.Results) == 0 {
				return fmt.Errorf("lagu tidak ditemukan")
			}
			var b strings.Builder
			b.WriteString(fmt.Sprintf("🎶 *HASIL PENCARIAN LAGU: %s*\n━━━━━━━━━━━━━━━━━━━━\n", c.Text))
			for i, s := range res.Results {
				b.WriteString(fmt.Sprintf("%d. *%s* — %s\n   Album: _%s_\n", i+1, s.TrackName, s.ArtistName, s.AlbumName))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})
}
