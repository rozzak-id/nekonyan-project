package plugins

import (
	"fmt"
	"net/url"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func registerRandomAnime(r *bot.Router) {
	// waifu.pics SFW categories
	waifuCats := []string{"waifu", "neko", "shinobu", "megumin", "hug", "kiss", "pat", "slap", "wink", "poke", "dance", "cringe", "smile", "blush", "wave"}
	for _, cat := range waifuCats {
		cName := cat
		r.Register(bot.Command{
			Name:        cName,
			Category:    "anime",
			Cooldown:    4,
			Description: "Kirim gambar anime random kategori " + cName,
			Handler: func(c *bot.Context) error {
				var res struct {
					URL string `json:"url"`
				}
				if err := util.HTTPGetJSON("https://api.waifu.pics/sfw/"+cName, &res, nil); err != nil || res.URL == "" {
					return fmt.Errorf("gagal mengambil gambar %s", cName)
				}
				img, _, err := util.HTTPGet(res.URL, nil)
				if err != nil {
					return err
				}
				return c.SendImage(img, fmt.Sprintf("🍥 *%s* — %s", strings.ToUpper(cName), c.Cfg.Bot.Name))
			},
		})
	}

	r.Register(bot.Command{
		Name: "topanime", Category: "anime", Cooldown: 5,
		Description: "Daftar 10 anime terbaik versi MyAnimeList",
		Handler: func(c *bot.Context) error {
			var res struct {
				Data []struct {
					Title    string  `json:"title"`
					Score    float64 `json:"score"`
					Episodes int     `json:"episodes"`
					URL      string  `json:"url"`
				} `json:"data"`
			}
			if err := util.HTTPGetJSON("https://api.jikan.moe/v4/top/anime?limit=10", &res, nil); err != nil {
				return err
			}
			var b strings.Builder
			b.WriteString("🏆 *TOP 10 ANIME (MAL)*\n━━━━━━━━━━━━━━━━━━━━\n")
			for i, a := range res.Data {
				b.WriteString(fmt.Sprintf("%d. *%s* ⭐ %.2f (%d eps)\n", i+1, a.Title, a.Score, a.Episodes))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name: "anime", Aliases: []string{"animesearch"}, Category: "anime", Cooldown: 5,
		Description: "Cari detail anime di MyAnimeList (.anime Frieren)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.anime Frieren`")
				return err
			}
			var res struct {
				Data []struct {
					Title    string  `json:"title"`
					Score    float64 `json:"score"`
					Episodes int     `json:"episodes"`
					Status   string  `json:"status"`
					Synopsis string  `json:"synopsis"`
					URL      string  `json:"url"`
					Images   struct {
						JPG struct{ ImageURL string `json:"image_url"` } `json:"jpg"`
					} `json:"images"`
				} `json:"data"`
			}
			if err := util.HTTPGetJSON("https://api.jikan.moe/v4/anime?q="+url.QueryEscape(c.Text)+"&limit=1", &res, nil); err != nil || len(res.Data) == 0 {
				return fmt.Errorf("anime tidak ditemukan")
			}
			a := res.Data[0]
			txt := fmt.Sprintf("🍥 *%s*\n━━━━━━━━━━━━━━━━━━━━\n• Skor: ⭐ *%.2f*\n• Episode: *%d*\n• Status: %s\n\n*Sinopsis:*\n%s\n\n🔗 %s",
				a.Title, a.Score, a.Episodes, a.Status, util.Truncate(a.Synopsis, 500), a.URL)
			if a.Images.JPG.ImageURL != "" {
				if img, _, err := util.HTTPGet(a.Images.JPG.ImageURL, nil); err == nil {
					return c.SendImage(img, txt)
				}
			}
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "kucing", Aliases: []string{"cat"}, Category: "random", Cooldown: 4,
		Description: "Kirim foto kucing lucu acak",
		Handler: func(c *bot.Context) error {
			var res []struct{ URL string `json:"url"` }
			if err := util.HTTPGetJSON("https://api.thecatapi.com/v1/images/search", &res, nil); err != nil || len(res) == 0 {
				return fmt.Errorf("gagal mengambil foto kucing")
			}
			img, _, err := util.HTTPGet(res[0].URL, nil)
			if err != nil {
				return err
			}
			return c.SendImage(img, "🐱 Meow~")
		},
	})

	r.Register(bot.Command{
		Name: "anjing", Aliases: []string{"dog"}, Category: "random", Cooldown: 4,
		Description: "Kirim foto anjing lucu acak",
		Handler: func(c *bot.Context) error {
			var res struct{ Message string `json:"message"` }
			if err := util.HTTPGetJSON("https://dog.ceo/api/breeds/image/random", &res, nil); err != nil || res.Message == "" {
				return fmt.Errorf("gagal mengambil foto anjing")
			}
			img, _, err := util.HTTPGet(res.Message, nil)
			if err != nil {
				return err
			}
			return c.SendImage(img, "🐶 Woof~")
		},
	})

	r.Register(bot.Command{
		Name: "meme", Category: "random", Cooldown: 4,
		Description: "Kirim meme acak dari Reddit",
		Handler: func(c *bot.Context) error {
			var res struct {
				Title string `json:"title"`
				URL   string `json:"url"`
			}
			if err := util.HTTPGetJSON("https://meme-api.com/gimme", &res, nil); err != nil || res.URL == "" {
				return fmt.Errorf("gagal mengambil meme")
			}
			img, _, err := util.HTTPGet(res.URL, nil)
			if err != nil {
				return err
			}
			return c.SendImage(img, "😂 "+res.Title)
		},
	})
}
