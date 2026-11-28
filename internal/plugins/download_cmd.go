package plugins

import (
	"fmt"
	"net/url"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func registerDownload(r *bot.Router) {
	// TikTok Video (No Watermark) — using TikWM public API + OURIN's YuuLabs fallback
	r.Register(bot.Command{
		Name: "tiktok", Aliases: []string{"tt", "ttdl", "tiktokdl"}, Category: "download", Cooldown: 5, Energi: 1,
		Description: "Download video TikTok tanpa watermark",
		Handler: func(c *bot.Context) error {
			if !strings.Contains(c.Text, "tiktok.com") {
				_, err := c.Reply("❌ Masukkan link TikTok. Contoh: `.tt https://vt.tiktok.com/...`")
				return err
			}
			c.React("⏳")
			var res struct {
				Code int `json:"code"`
				Data struct {
					Title  string `json:"title"`
					Play   string `json:"play"`
					Author struct {
						Nickname string `json:"nickname"`
					} `json:"author"`
				} `json:"data"`
			}
			if err := util.HTTPGetJSON("https://www.tikwm.com/api/?url="+url.QueryEscape(c.Text), &res, nil); err == nil && res.Code == 0 && res.Data.Play != "" {
				vid, _, err := util.HTTPGet(res.Data.Play, nil)
				if err != nil {
					return err
				}
				c.React("✅")
				return c.SendVideo(vid, fmt.Sprintf("🎵 *TikTok Downloader*\n• Author: %s\n• Caption: %s", res.Data.Author.Nickname, util.Truncate(res.Data.Title, 200)))
			}
			// Fallback OURIN YuuLabs
			var yl struct {
				Status bool `json:"status"`
				Result struct {
					Description string `json:"description"`
					Author      string `json:"author"`
					VideoURL    string `json:"videoUrl"`
				} `json:"result"`
			}
			if err := util.HTTPGetJSON("https://api.yuulabs.web.id/api/downloader/tiktok?url="+url.QueryEscape(c.Text), &yl, nil); err == nil && yl.Status && yl.Result.VideoURL != "" {
				vid, _, err := util.HTTPGet(yl.Result.VideoURL, nil)
				if err != nil {
					return err
				}
				c.React("✅")
				return c.SendVideo(vid, fmt.Sprintf("🎵 *TikTok Downloader*\n• Author: %s\n• %s", yl.Result.Author, util.Truncate(yl.Result.Description, 200)))
			}
			return fmt.Errorf("gagal mengunduh video TikTok")
		},
	})

	r.Register(bot.Command{
		Name: "ttmp3", Aliases: []string{"tiktokmp3"}, Category: "download", Cooldown: 5, Energi: 1,
		Description: "Download audio MP3 dari TikTok",
		Handler: func(c *bot.Context) error {
			if !strings.Contains(c.Text, "tiktok.com") {
				_, err := c.Reply("❌ Masukkan link TikTok.")
				return err
			}
			c.React("⏳")
			var res struct {
				Code int `json:"code"`
				Data struct {
					Music string `json:"music"`
				} `json:"data"`
			}
			if err := util.HTTPGetJSON("https://www.tikwm.com/api/?url="+url.QueryEscape(c.Text), &res, nil); err != nil || res.Code != 0 || res.Data.Music == "" {
				return fmt.Errorf("gagal mengambil audio TikTok")
			}
			aud, _, err := util.HTTPGet(res.Data.Music, nil)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendAudio(aud, false)
		},
	})

	// Instagram Downloader (OURIN Azbry API)
	r.Register(bot.Command{
		Name: "instagram", Aliases: []string{"ig", "igdl"}, Category: "download", Cooldown: 5, Energi: 1,
		Description: "Download video/foto Instagram",
		Handler: func(c *bot.Context) error {
			if !strings.Contains(c.Text, "instagram.com") {
				_, err := c.Reply("❌ Masukkan link Instagram. Contoh: `.ig https://www.instagram.com/reel/...`")
				return err
			}
			c.React("⏳")
			var res struct {
				Status bool   `json:"status"`
				Author string `json:"author"`
				Links  []struct {
					Type string `json:"type"`
					URL  string `json:"url"`
					Text string `json:"text"`
				} `json:"links"`
			}
			if err := util.HTTPGetJSON("https://api.azbry.com/api/download/instagramv2?url="+url.QueryEscape(c.Text), &res, nil); err != nil || !res.Status || len(res.Links) == 0 {
				return fmt.Errorf("gagal mengambil media Instagram")
			}
			item := res.Links[0]
			data, _, err := util.HTTPGet(item.URL, nil)
			if err != nil {
				return err
			}
			c.React("✅")
			if strings.Contains(strings.ToLower(item.Type), "video") || strings.Contains(strings.ToLower(item.URL), ".mp4") {
				return c.SendVideo(data, "📸 *Instagram Downloader* — "+res.Author)
			}
			return c.SendImage(data, "📸 *Instagram Downloader* — "+res.Author)
		},
	})

	// YouTube MP3 / MP4
	r.Register(bot.Command{
		Name: "ytmp3", Aliases: []string{"yta"}, Category: "download", Cooldown: 6, Energi: 1,
		Description: "Download audio MP3 dari YouTube",
		Handler: func(c *bot.Context) error {
			if !strings.Contains(c.Text, "youtu") {
				_, err := c.Reply("❌ Masukkan link YouTube. Contoh: `.ytmp3 https://youtu.be/...`")
				return err
			}
			c.React("⏳")
			var res struct {
				Status bool `json:"status"`
				Result struct {
					Title       string `json:"title"`
					DownloadURL string `json:"download_url"`
					URL         string `json:"url"`
				} `json:"result"`
			}
			if err := util.HTTPGetJSON("https://api.siputzx.my.id/api/d/ytmp3?url="+url.QueryEscape(c.Text), &res, nil); err != nil || !res.Status {
				return fmt.Errorf("gagal mengunduh YouTube MP3")
			}
			dl := res.Result.DownloadURL
			if dl == "" {
				dl = res.Result.URL
			}
			if dl == "" {
				return fmt.Errorf("link download tidak tersedia")
			}
			aud, _, err := util.HTTPGet(dl, nil)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendAudio(aud, false)
		},
	})

	r.Register(bot.Command{
		Name: "ytmp4", Aliases: []string{"ytv"}, Category: "download", Cooldown: 6, Energi: 1,
		Description: "Download video MP4 dari YouTube",
		Handler: func(c *bot.Context) error {
			if !strings.Contains(c.Text, "youtu") {
				_, err := c.Reply("❌ Masukkan link YouTube. Contoh: `.ytmp4 https://youtu.be/...`")
				return err
			}
			c.React("⏳")
			var res struct {
				Status bool `json:"status"`
				Result struct {
					Title       string `json:"title"`
					DownloadURL string `json:"download_url"`
					URL         string `json:"url"`
				} `json:"result"`
			}
			if err := util.HTTPGetJSON("https://api.siputzx.my.id/api/d/ytmp4?url="+url.QueryEscape(c.Text), &res, nil); err != nil || !res.Status {
				return fmt.Errorf("gagal mengunduh YouTube MP4")
			}
			dl := res.Result.DownloadURL
			if dl == "" {
				dl = res.Result.URL
			}
			if dl == "" {
				return fmt.Errorf("link download tidak tersedia")
			}
			vid, _, err := util.HTTPGet(dl, nil)
			if err != nil {
				return err
			}
			c.React("✅")
			return c.SendVideo(vid, "🎬 "+res.Result.Title)
		},
	})

	// GitHub Repo ZIP Downloader
	r.Register(bot.Command{
		Name: "githubdl", Aliases: []string{"gitclone"}, Category: "download", Cooldown: 5,
		Description: "Download repository GitHub sebagai file ZIP (.gitclone user/repo)",
		Handler: func(c *bot.Context) error {
			repo := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(c.Text), "https://github.com/"), "http://github.com/")
			repo = strings.TrimSuffix(strings.Trim(repo, "/"), ".git")
			parts := strings.Split(repo, "/")
			if len(parts) < 2 {
				_, err := c.Reply("❌ Contoh: `.gitclone polymorfa/hypermeow`")
				return err
			}
			c.React("⏳")
			zipURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/zipball", parts[0], parts[1])
			data, status, err := util.HTTPGet(zipURL, nil)
			if err != nil || status != 200 {
				return fmt.Errorf("repository tidak ditemukan atau privat")
			}
			c.React("✅")
			return c.SendDocument(data, parts[1]+".zip", "application/zip", fmt.Sprintf("📦 GitHub Repo: %s/%s", parts[0], parts[1]))
		},
	})
}
