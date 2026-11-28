package plugins

import (
	"fmt"
	"net/url"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func registerStalker(r *bot.Router) {
	r.Register(bot.Command{
		Name: "ghstalk", Aliases: []string{"githubstalk"}, Category: "stalker", Cooldown: 4,
		Description: "Stalk profil akun GitHub (.ghstalk polymorfa)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.ghstalk polymorfa`")
				return err
			}
			var u struct {
				Login     string `json:"login"`
				Name      string `json:"name"`
				Bio       string `json:"bio"`
				Repos     int    `json:"public_repos"`
				Followers int    `json:"followers"`
				Following int    `json:"following"`
				Location  string `json:"location"`
				AvatarURL string `json:"avatar_url"`
				HTMLURL   string `json:"html_url"`
			}
			if err := util.HTTPGetJSON("https://api.github.com/users/"+url.PathEscape(c.Text), &u, nil); err != nil || u.Login == "" {
				return fmt.Errorf("user GitHub tidak ditemukan")
			}
			txt := fmt.Sprintf(
				"🐙 *GITHUB STALK — %s*\n━━━━━━━━━━━━━━━━━━━━\n"+
					"• Nama: *%s*\n• Bio: %s\n• Lokasi: %s\n• Public Repo: *%d*\n• Followers: *%d* | Following: *%d*\n• URL: %s",
				u.Login, u.Name, u.Bio, u.Location, u.Repos, u.Followers, u.Following, u.HTMLURL)
			if u.AvatarURL != "" {
				if img, _, err := util.HTTPGet(u.AvatarURL, nil); err == nil {
					return c.SendImage(img, txt)
				}
			}
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "npmstalk", Category: "stalker", Cooldown: 4,
		Description: "Stalk detail package NPM (.npmstalk express)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Contoh: `.npmstalk express`")
				return err
			}
			var pkg struct {
				Name        string            `json:"name"`
				Description string            `json:"description"`
				License     string            `json:"license"`
				DistTags    map[string]string `json:"dist-tags"`
			}
			if err := util.HTTPGetJSON("https://registry.npmjs.org/"+url.PathEscape(c.Text), &pkg, nil); err != nil || pkg.Name == "" {
				return fmt.Errorf("package NPM tidak ditemukan")
			}
			txt := fmt.Sprintf("📦 *NPM STALK — %s*\n━━━━━━━━━━━━━━━━━━━━\n• Latest: `%s`\n• License: %s\n• Deskripsi: %s\n• Link: https://www.npmjs.com/package/%s",
				pkg.Name, pkg.DistTags["latest"], pkg.License, pkg.Description, pkg.Name)
			_, err := c.Reply(txt)
			return err
		},
	})
}
