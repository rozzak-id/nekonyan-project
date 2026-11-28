package plugins

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

var (
	vercelMu    sync.RWMutex
	vercelToken string
)

func getVercelHeaders() (map[string]string, error) {
	vercelMu.RLock()
	tok := vercelToken
	vercelMu.RUnlock()
	if tok == "" {
		return nil, fmt.Errorf("token Vercel belum diatur. Ketik *.setvercel <token>* dulu")
	}
	return map[string]string{
		"Authorization": "Bearer " + tok,
	}, nil
}

func registerVercel(r *bot.Router) {
	r.Register(bot.Command{
		Name: "setvercel", Category: "vercel", IsOwner: true,
		Description: "Set API token Vercel untuk manajemen project",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Format: *.setvercel <vercel_api_token>*")
				return err
			}
			vercelMu.Lock()
			vercelToken = strings.TrimSpace(c.Text)
			vercelMu.Unlock()
			_, err := c.Reply("Token Vercel berhasil disimpan di sesi aktif.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "vlist", Category: "vercel", IsOwner: true,
		Description: "Lihat daftar project di akun Vercel",
		Handler: func(c *bot.Context) error {
			hdr, err := getVercelHeaders()
			if err != nil {
				return err
			}
			var res struct {
				Projects []struct {
					ID        string `json:"id"`
					Name      string `json:"name"`
					Framework string `json:"framework"`
				} `json:"projects"`
			}
			if err := util.HTTPGetJSON("https://api.vercel.com/v9/projects?limit=20", &res, hdr); err != nil {
				return err
			}
			if len(res.Projects) == 0 {
				_, err := c.Reply("Belum ada project di akun Vercel.")
				return err
			}
			var b strings.Builder
			b.WriteString("*DAFTAR PROJECT VERCEL*\n\n")
			for i, p := range res.Projects {
				fw := p.Framework
				if fw == "" {
					fw = "static"
				}
				b.WriteString(fmt.Sprintf("%d. *%s* - %s\n", i+1, p.Name, fw))
			}
			_, err = c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name: "vinfo", Category: "vercel", IsOwner: true,
		Description: "Lihat detail project Vercel (.vinfo nama_project)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.vinfo my-web*")
				return err
			}
			hdr, err := getVercelHeaders()
			if err != nil {
				return err
			}
			var p struct {
				ID        string `json:"id"`
				Name      string `json:"name"`
				Framework string `json:"framework"`
				NodeVer   string `json:"nodeVersion"`
			}
			if err := util.HTTPGetJSON("https://api.vercel.com/v9/projects/"+url.PathEscape(c.Text), &p, hdr); err != nil {
				return err
			}
			txt := fmt.Sprintf("*INFO VERCEL PROJECT*\n\n• Nama: *%s*\n• ID: `%s`\n• Framework: *%s*\n• Node: *%s*",
				p.Name, p.ID, p.Framework, p.NodeVer)
			_, err = c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "vdeployments", Category: "vercel", IsOwner: true,
		Description: "Lihat daftar deployment terbaru di Vercel",
		Handler: func(c *bot.Context) error {
			hdr, err := getVercelHeaders()
			if err != nil {
				return err
			}
			var res struct {
				Deployments []struct {
					Name  string `json:"name"`
					URL   string `json:"url"`
					State string `json:"state"`
				} `json:"deployments"`
			}
			if err := util.HTTPGetJSON("https://api.vercel.com/v6/deployments?limit=10", &res, hdr); err != nil {
				return err
			}
			var b strings.Builder
			b.WriteString("*DEPLOYMENT VERCEL TERBARU*\n\n")
			for i, d := range res.Deployments {
				b.WriteString(fmt.Sprintf("%d. *%s* - %s\n   https://%s\n", i+1, d.Name, d.State, d.URL))
			}
			_, err = c.Reply(b.String())
			return err
		},
	})

	r.Register(bot.Command{
		Name: "vdomain", Category: "vercel", IsOwner: true,
		Description: "Lihat domain terhubung pada project Vercel (.vdomain nama_project)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.vdomain my-web*")
				return err
			}
			hdr, err := getVercelHeaders()
			if err != nil {
				return err
			}
			var res struct {
				Domains []struct {
					Name     string `json:"name"`
					Verified bool   `json:"verified"`
				} `json:"domains"`
			}
			if err := util.HTTPGetJSON("https://api.vercel.com/v9/projects/"+url.PathEscape(c.Text)+"/domains", &res, hdr); err != nil {
				return err
			}
			if len(res.Domains) == 0 {
				_, err := c.Reply("Tidak ada custom domain pada project ini.")
				return err
			}
			var lines []string
			for _, d := range res.Domains {
				st := "Belum Verifikasi"
				if d.Verified {
					st = "Terverifikasi"
				}
				lines = append(lines, fmt.Sprintf("• %s - *%s*", d.Name, st))
			}
			_, err = c.Reply("*DOMAIN PROJECT*\n\n" + strings.Join(lines, "\n"))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "vdelete", Category: "vercel", IsOwner: true,
		Description: "Hapus project Vercel (.vdelete nama_project)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.vdelete my-web*")
				return err
			}
			hdr, err := getVercelHeaders()
			if err != nil {
				return err
			}
			req, _ := http.NewRequest(http.MethodDelete, "https://api.vercel.com/v9/projects/"+url.PathEscape(c.Text), nil)
			for k, v := range hdr {
				req.Header.Set(k, v)
			}
			resp, err := util.HTTPClient.Do(req)
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			if resp.StatusCode >= 300 {
				return fmt.Errorf("gagal menghapus project status %d", resp.StatusCode)
			}
			_, err = c.Reply("Project *" + c.Text + "* berhasil dihapus dari Vercel.")
			return err
		},
	})
}
