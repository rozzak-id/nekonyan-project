package plugins

import (
	"fmt"
	"regexp"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/media"
	"nekonyan-project/internal/util"
)

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

// fetchAnimeMedia fetches an anime image or GIF URL from nekos.best (fast & reliable in Indonesia) with nekos.life fallback.
func fetchAnimeMedia(category string) ([]byte, bool, error) {
	mapped := map[string]string{
		"shinobu":  "kitsune",
		"megumin":  "waifu",
		"cringe":   "facepalm",
		"bonk":     "punch",
		"bully":    "kick",
		"glomp":    "hug",
		"lick":     "peck",
		"kill":     "shoot",
		"waifu":    "waifu",
		"neko":     "neko",
		"hug":      "hug",
		"kiss":     "kiss",
		"pat":      "pat",
		"slap":     "slap",
		"wink":     "wink",
		"poke":     "poke",
		"dance":    "dance",
		"smile":    "smile",
		"blush":    "blush",
		"wave":     "wave",
		"bite":     "bite",
		"cuddle":   "cuddle",
		"highfive": "highfive",
		"handhold": "handhold",
		"yeet":     "yeet",
	}
	ep, ok := mapped[strings.ToLower(category)]
	if !ok {
		ep = "waifu"
	}

	var mediaURL string
	var nb struct {
		Results []struct {
			URL string `json:"url"`
		} `json:"results"`
	}
	if err := util.HTTPGetJSON("https://nekos.best/api/v2/"+ep, &nb, nil); err == nil && len(nb.Results) > 0 && nb.Results[0].URL != "" {
		mediaURL = nb.Results[0].URL
	}

	if mediaURL == "" {
		var nl struct {
			URL string `json:"url"`
		}
		if err := util.HTTPGetJSON("https://nekos.life/api/v2/img/neko", &nl, nil); err == nil && nl.URL != "" {
			mediaURL = nl.URL
		}
	}

	if mediaURL == "" {
		return nil, false, fmt.Errorf("gagal mengambil gambar %s", category)
	}

	raw, status, err := util.HTTPGet(mediaURL, nil)
	if err != nil || status != 200 || len(raw) < 200 {
		return nil, false, fmt.Errorf("gagal mengunduh media %s", category)
	}

	isGIF := strings.HasSuffix(strings.ToLower(mediaURL), ".gif")
	return raw, isGIF, nil
}

func sendAnimeMedia(c *bot.Context, raw []byte, isGIF bool, caption string) error {
	if isGIF {
		if mp4, err := media.GIFToMP4(raw); err == nil && len(mp4) > 0 {
			return c.SendVideo(mp4, caption)
		}
	}
	return c.SendImage(raw, caption)
}

func registerRandomAnime(r *bot.Router) {
	waifuCats := []string{"waifu", "neko", "shinobu", "megumin", "hug", "kiss", "pat", "slap", "wink", "poke", "dance", "cringe", "smile", "blush", "wave"}
	for _, cat := range waifuCats {
		cName := cat
		r.Register(bot.Command{
			Name:        cName,
			Category:    "anime",
			Cooldown:    4,
			Description: "Kirim gambar anime random kategori " + cName,
			Handler: func(c *bot.Context) error {
				raw, isGIF, err := fetchAnimeMedia(cName)
				if err != nil {
					return err
				}
				return sendAnimeMedia(c, raw, isGIF, fmt.Sprintf("*%s* — %s", strings.ToUpper(cName), c.Cfg.Bot.Name))
			},
		})
	}

	// Top 10 Anime via AniList GraphQL (fast & unblocked)
	r.Register(bot.Command{
		Name: "topanime", Category: "anime", Cooldown: 5,
		Description: "Daftar 10 anime terbaik versi AniList",
		Handler: func(c *bot.Context) error {
			payload := map[string]any{
				"query": `query { Page(page: 1, perPage: 10) { media(type: ANIME, sort: SCORE_DESC) { title { romaji } averageScore episodes siteUrl } } }`,
			}
			var res struct {
				Data struct {
					Page struct {
						Media []struct {
							Title        struct{ Romaji string `json:"romaji"` } `json:"title"`
							AverageScore int                                     `json:"averageScore"`
							Episodes     int                                     `json:"episodes"`
							SiteURL      string                                  `json:"siteUrl"`
						} `json:"media"`
					} `json:"Page"`
				} `json:"data"`
			}
			if err := util.HTTPPostJSON("https://graphql.anilist.co", payload, &res, nil); err != nil || len(res.Data.Page.Media) == 0 {
				return fmt.Errorf("gagal mengambil daftar top anime")
			}
			var b strings.Builder
			b.WriteString("*TOP 10 ANIME*\n\n")
			for i, a := range res.Data.Page.Media {
				b.WriteString(fmt.Sprintf("%d. *%s* — Skor %d/100 — %d eps\n", i+1, a.Title.Romaji, a.AverageScore, a.Episodes))
			}
			_, err := c.Reply(b.String())
			return err
		},
	})

	// Search Anime via AniList GraphQL
	r.Register(bot.Command{
		Name: "anime", Aliases: []string{"animesearch"}, Category: "anime", Cooldown: 5,
		Description: "Cari detail anime di AniList (.anime Naruto)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.anime Frieren*")
				return err
			}
			payload := map[string]any{
				"query": `query ($search: String) { Media(search: $search, type: ANIME) { title { romaji english } averageScore episodes status description(asHtml: false) siteUrl coverImage { large } } }`,
				"variables": map[string]string{
					"search": c.Text,
				},
			}
			var res struct {
				Data struct {
					Media *struct {
						Title struct {
							Romaji  string `json:"romaji"`
							English string `json:"english"`
						} `json:"title"`
						AverageScore int    `json:"averageScore"`
						Episodes     int    `json:"episodes"`
						Status       string `json:"status"`
						Description  string `json:"description"`
						SiteURL      string `json:"siteUrl"`
						CoverImage   struct {
							Large string `json:"large"`
						} `json:"coverImage"`
					} `json:"Media"`
				} `json:"data"`
			}
			if err := util.HTTPPostJSON("https://graphql.anilist.co", payload, &res, nil); err != nil || res.Data.Media == nil {
				return fmt.Errorf("anime tidak ditemukan")
			}
			a := res.Data.Media
			cleanDesc := strings.TrimSpace(htmlTagRe.ReplaceAllString(a.Description, ""))
			txt := fmt.Sprintf("*%s*\n\n• Skor: *%d/100*\n• Episode: *%d*\n• Status: *%s*\n\n*Sinopsis:*\n%s\n\n%s",
				a.Title.Romaji, a.AverageScore, a.Episodes, a.Status, util.Truncate(cleanDesc, 500), a.SiteURL)
			if a.CoverImage.Large != "" {
				if img, _, err := util.HTTPGet(a.CoverImage.Large, nil); err == nil && len(img) > 500 {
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
			return c.SendImage(img, "Meow~")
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
			return c.SendImage(img, "Woof~")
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
			return c.SendImage(img, res.Title)
		},
	})
}
