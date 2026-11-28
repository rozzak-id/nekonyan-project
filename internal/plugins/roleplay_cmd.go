package plugins

import (
	"fmt"
	"sync"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

var (
	rpMu    sync.RWMutex
	rpMoods = map[string]string{}
)

func registerRoleplay(r *bot.Router) {
	actions := []struct {
		cmd  string
		verb string
		cat  string
	}{
		{"bite", "menggigit", "bite"},
		{"bonk", "membonk kepala", "bonk"},
		{"cuddle", "memeluk erat", "cuddle"},
		{"bully", "mengisengi", "bully"},
		{"highfive", "tos bareng", "highfive"},
		{"handhold", "menggenggam tangan", "handhold"},
		{"glomp", "menerjang peluk", "glomp"},
		{"lick", "menjilat", "lick"},
		{"yeet", "melempar", "yeet"},
		{"kill", "menghabisi", "kill"},
	}

	for _, a := range actions {
		act := a
		r.Register(bot.Command{
			Name:        act.cmd,
			Category:    "roleplay",
			Cooldown:    4,
			Description: "Roleplay " + act.cmd + " ke member lain",
			Handler: func(c *bot.Context) error {
				var res struct {
					URL string `json:"url"`
				}
				if err := util.HTTPGetJSON("https://api.waifu.pics/sfw/"+act.cat, &res, nil); err != nil || res.URL == "" {
					return fmt.Errorf("gagal mengambil media roleplay")
				}
				img, _, err := util.HTTPGet(res.URL, nil)
				if err != nil {
					return err
				}
				caption := fmt.Sprintf("*%s* melakukan %s!", c.PushName, act.cmd)
				if ts := c.TargetJIDs(); len(ts) > 0 {
					caption = fmt.Sprintf("*%s* %s @%s!", c.PushName, act.verb, ts[0].User)
				}
				return c.SendImage(img, caption)
			},
		})
	}

	r.Register(bot.Command{
		Name:        "rpmood",
		Category:    "roleplay",
		Description: "Atur mood roleplay kamu (.rpmood bahagia)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				rpMu.RLock()
				m := rpMoods[c.SenderStr]
				rpMu.RUnlock()
				if m == "" {
					m = "Netral"
				}
				_, err := c.Reply("Mood roleplay kamu saat ini: *" + m + "*")
				return err
			}
			rpMu.Lock()
			rpMoods[c.SenderStr] = c.Text
			rpMu.Unlock()
			_, err := c.Reply("Mood roleplay kamu diatur ke *" + c.Text + "*.")
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "rpprofile",
		Category:    "roleplay",
		Description: "Lihat profil roleplay kamu",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			rpMu.RLock()
			m := rpMoods[c.SenderStr]
			rpMu.RUnlock()
			if m == "" {
				m = "Netral"
			}
			partner := "Belum ada"
			if u.Partner != "" {
				partner = "@" + u.Partner[:len(u.Partner)-len("@s.whatsapp.net")]
			}
			txt := fmt.Sprintf("*ROLEPLAY PROFILE*\n\n• Nama: *%s*\n• Mood: *%s*\n• Level: *%d*\n• Pasangan: %s", u.Name, m, u.Level, partner)
			_, err := c.Reply(txt)
			return err
		},
	})
}
