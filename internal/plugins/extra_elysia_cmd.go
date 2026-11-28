package plugins

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/config"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

var (
	bdayMu   sync.RWMutex
	birthdays = map[string]string{} // jid -> "DD-MM"
)

var bankTebakBendera = []qaPair{
	{"🇮🇩", "indonesia"},
	{"🇯🇵", "jepang"},
	{"🇰🇷", "korea selatan"},
	{"🇲🇾", "malaysia"},
	{"🇸🇬", "singapura"},
	{"🇹🇭", "thailand"},
	{"🇧🇷", "brasil"},
	{"🇫🇷", "prancis"},
	{"🇩🇪", "jerman"},
	{"🇮🇹", "italia"},
}

var bankTebakEmoji = []qaPair{
	{"🔥 + 🦊", "firefox"},
	{"🍎 + 📱", "iphone"},
	{"🌧️ + 🌈", "pelangi"},
	{"🕷️ + 👨", "spiderman"},
	{"🦇 + 👨", "batman"},
	{"❄️ + 👑", "frozen"},
	{"⭐ + ⚔️", "star wars"},
}

var bankTebakKimia = []qaPair{
	{"Simbol unsur Oksigen", "o"},
	{"Simbol unsur Emas", "au"},
	{"Simbol unsur Besi", "fe"},
	{"Simbol unsur Perak", "ag"},
	{"Rumus kimia Air", "h2o"},
	{"Rumus kimia Garam Dapur", "nacl"},
	{"Rumus kimia Karbon Dioksida", "co2"},
}

var bankTebakKalimat = []qaPair{
	{"Berakit-rakit ke hulu, berenang-renang ke ...", "tepian"},
	{"Bagai air di daun ...", "talas"},
	{"Ada udang di balik ...", "batu"},
	{"Besar pasak daripada ...", "tiang"},
	{"Sambil menyelam minum ...", "air"},
}

func registerExtraElysia(r *bot.Router) {
	// Extra Tebak Games
	r.Register(bot.Command{Name: "tebakbendera", Category: "game", Cooldown: 3, Description: "Game tebak nama negara dari bendera", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Tebak Bendera", bankTebakBendera, 2500)
	}})
	r.Register(bot.Command{Name: "tebakemoji", Category: "game", Cooldown: 3, Description: "Game tebak kata dari gabungan emoji", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Tebak Emoji", bankTebakEmoji, 2500)
	}})
	r.Register(bot.Command{Name: "tebakkimia", Category: "game", Cooldown: 3, Description: "Game tebak simbol dan rumus kimia", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Tebak Kimia", bankTebakKimia, 3000)
	}})
	r.Register(bot.Command{Name: "tebakkalimat", Category: "game", Cooldown: 3, Description: "Game lengkapi peribahasa Indonesia", Handler: func(c *bot.Context) error {
		return startQuiz(c, "Tebak Kalimat", bankTebakKalimat, 2500)
	}})

	r.Register(bot.Command{
		Name: "blackjack", Aliases: []string{"bj"}, Category: "game", Cooldown: 5,
		Description: "Main Blackjack lawan bandar (.blackjack [taruhan])",
		Handler: func(c *bot.Context) error {
			bet := int64(1000)
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Koin < bet {
				_, err := c.Reply("Koin kamu kurang dari 1.000.")
				return err
			}
			p1, p2 := util.RandInt(2, 11), util.RandInt(2, 10)
			d1, d2 := util.RandInt(2, 11), util.RandInt(2, 10)
			pSum, dSum := p1+p2, d1+d2
			if pSum > 21 {
				pSum -= 10
			}
			if dSum > 21 {
				dSum -= 10
			}
			var res string
			var delta int64
			if pSum > dSum {
				delta = bet
				res = "KAMU MENANG! +" + util.FormatNumber(bet) + " Koin"
			} else if pSum < dSum {
				delta = -bet
				res = "BANDAR MENANG! -" + util.FormatNumber(bet) + " Koin"
			} else {
				res = "SERI! Koin kembali."
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) { usr.Koin += delta })
			_, err := c.Reply(fmt.Sprintf("*BLACKJACK*\n\n• Kartu Kamu: *%d* + *%d* = *%d*\n• Kartu Bandar: *%d* + *%d* = *%d*\n\n*%s*", p1, p2, pSum, d1, d2, dSum, res))
			return err
		},
	})

	// Cari Fitur
	r.Register(bot.Command{
		Name: "carifitur", Aliases: []string{"searchcmd", "findcmd"}, Category: "main",
		Description: "Cari command bot berdasarkan kata kunci (.carifitur sticker)",
		Handler: func(c *bot.Context) error {
			q := strings.ToLower(strings.TrimSpace(c.Text))
			if q == "" {
				_, err := c.Reply("Contoh: *.carifitur tiktok*")
				return err
			}
			var found []string
			for _, cmd := range r.AllCommands() {
				if strings.Contains(cmd.Name, q) || strings.Contains(strings.ToLower(cmd.Description), q) || strings.Contains(cmd.Category, q) {
					found = append(found, fmt.Sprintf("│ ◦ %s%s - %s", c.Prefix, cmd.Name, cmd.Description))
					if len(found) >= 20 {
						break
					}
				}
			}
			if len(found) == 0 {
				_, err := c.Reply("Tidak ada fitur yang cocok dengan *" + q + "*.")
				return err
			}
			body := fmt.Sprintf("╭─「 *HASIL CARI: %s* 」\n%s\n╰────────────────", strings.ToUpper(q), strings.Join(found, "\n"))
			_, err := c.Reply(body)
			return err
		},
	})

	// Cek Serial Number registrasi
	r.Register(bot.Command{
		Name: "ceksn", Category: "user", Description: "Cek serial number registrasi akun kamu",
		Handler: func(c *bot.Context) error {
			h := sha1.Sum([]byte("nekonyan:" + c.SenderStr))
			sn := strings.ToUpper(hex.EncodeToString(h[:])[:16])
			_, err := c.Reply("*SERIAL NUMBER*\n\n`" + sn + "`")
			return err
		},
	})

	// Birthday tracker
	r.Register(bot.Command{
		Name: "setbirthday", Aliases: []string{"birthday"}, Category: "user",
		Description: "Simpan tanggal ulang tahun kamu (.setbirthday 17-08)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.setbirthday 17-08*")
				return err
			}
			bdayMu.Lock()
			birthdays[c.SenderStr] = strings.TrimSpace(c.Text)
			bdayMu.Unlock()
			_, err := c.Reply("Tanggal ulang tahun disimpan: *" + strings.TrimSpace(c.Text) + "*.")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "birthdaylist", Category: "user", Description: "Lihat daftar ulang tahun yang tersimpan",
		Handler: func(c *bot.Context) error {
			bdayMu.RLock()
			defer bdayMu.RUnlock()
			if len(birthdays) == 0 {
				_, err := c.Reply("Belum ada data ulang tahun tersimpan.")
				return err
			}
			var lines []string
			for jid, d := range birthdays {
				lines = append(lines, fmt.Sprintf("• %s : *%s*", strings.Split(jid, "@")[0], d))
			}
			_, err := c.Reply("*DAFTAR ULANG TAHUN*\n\n" + strings.Join(lines, "\n"))
			return err
		},
	})

	// Cek Operator Seluler Indonesia
	r.Register(bot.Command{
		Name: "cekoperator", Aliases: []string{"provider"}, Category: "tools",
		Description: "Cek operator seluler dari nomor HP Indonesia (.cekoperator 0812xxx)",
		Handler: func(c *bot.Context) error {
			num := config.NormalizePhone(c.Text)
			if len(num) < 6 {
				_, err := c.Reply("Contoh: *.cekoperator 081234567890*")
				return err
			}
			local := "0" + strings.TrimPrefix(num, "62")
			if len(local) < 4 {
				_, err := c.Reply("Nomor tidak valid.")
				return err
			}
			p4 := local[:4]
			op := "Tidak diketahui"
			switch p4 {
			case "0811", "0812", "0813", "0821", "0822", "0823", "0852", "0853":
				op = "Telkomsel"
			case "0851":
				op = "Telkomsel / by.U"
			case "0814", "0815", "0816", "0855", "0856", "0857", "0858":
				op = "Indosat Ooredoo"
			case "0817", "0818", "0819", "0859", "0877", "0878":
				op = "XL Axiata"
			case "0831", "0832", "0833", "0838":
				op = "AXIS"
			case "0895", "0896", "0897", "0898", "0899":
				op = "Tri / 3 Indonesia"
			case "0881", "0882", "0883", "0884", "0885", "0886", "0887", "0888", "0889":
				op = "Smartfren"
			}
			_, err := c.Reply(fmt.Sprintf("*CEK OPERATOR*\n\n• Nomor: `%s`\n• Prefix: `%s`\n• Operator: *%s*", local, p4, op))
			return err
		},
	})
}
