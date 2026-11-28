package plugins

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

func registerRPG(r *bot.Router) {
	r.Register(bot.Command{
		Name: "rpg", Aliases: []string{"status", "stat"}, Category: "rpg",
		Description: "Lihat status RPG karakter kamu",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			txt := fmt.Sprintf(
				"🗡️ *RPG STATUS — %s*\n━━━━━━━━━━━━━━━━━━━━\n"+
					"• Level   : *%d* (EXP: %d/%d)\n"+
					"• ❤️ HP   : *%d / %d*\n"+
					"• ⚔️ ATK  : *%d* | 🛡️ DEF: *%d*\n"+
					"• 💰 Koin : *%s* | 🏦 Bank: *%s*\n"+
					"• 🗡️ Sword Lv.%d | 🛡️ Armor Lv.%d\n"+
					"• ⛏️ Pickaxe Lv.%d | 🎣 Rod Lv.%d",
				u.Name, u.Level, u.Exp, u.Level*1000, u.HP, u.MaxHP, u.Attack, u.Defense,
				util.FormatNumber(u.Koin), util.FormatNumber(u.Bank), u.Sword, u.Armor, u.Pickaxe, u.FishingRod)
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "tas", Aliases: []string{"inventory", "inv", "bag"}, Category: "rpg",
		Description: "Lihat isi tas / inventory RPG kamu",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if len(u.Inventory) == 0 {
				_, err := c.Reply("🎒 Tas kamu masih kosong! Coba `.mining`, `.fishing`, atau `.hunt`.")
				return err
			}
			var lines []string
			for k, v := range u.Inventory {
				if v > 0 {
					lines = append(lines, fmt.Sprintf("• *%s*: %d", k, v))
				}
			}
			if len(lines) == 0 {
				_, err := c.Reply("🎒 Tas kamu kosong.")
				return err
			}
			_, err := c.Reply("🎒 *INVENTORY RPG*\n━━━━━━━━━━━━━━━━━━━━\n" + strings.Join(lines, "\n"))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "adventure", Aliases: []string{"adv", "petualangan"}, Category: "rpg", Cooldown: 30,
		Description: "Berpetualang mencari harta karun & EXP",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.HP < 20 {
				_, err := c.Reply("❤️ HP kamu terlalu rendah! Ketik `.heal` dulu.")
				return err
			}
			places := []string{"Hutan Terlarang", "Gua Naga", "Reruntuhan Kuno", "Lembah Kristal", "Menara Penyihir"}
			dmg := util.RandInt(10, 25)
			koin := int64(util.RandInt(1000, 4500) * u.Level)
			exp := int64(util.RandInt(200, 600))
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.HP -= dmg
				if usr.HP < 0 {
					usr.HP = 0
				}
				usr.Koin += koin
				usr.Exp += exp
				usr.Inventory["potion"] += util.RandInt(0, 2)
			})
			_, err := c.Reply(fmt.Sprintf("🗺️ *ADVENTURE — %s*\n\nKamu menjelajah dan menemukan harta karun!\n• 💰 +%s Koin\n• ✨ +%d EXP\n• ❤️ -%d HP",
				util.PickRandom(places), util.FormatNumber(koin), exp, dmg))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "hunt", Aliases: []string{"berburu"}, Category: "rpg", Cooldown: 20,
		Description: "Berburu monster untuk mendapatkan daging, koin & EXP",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.HP < 15 {
				_, err := c.Reply("❤️ HP rendah! Ketik `.heal`.")
				return err
			}
			mobs := []string{"Slime", "Goblin", "Serigala Liar", "Orc", "Wyvern"}
			mob := util.PickRandom(mobs)
			koin := int64(util.RandInt(800, 3000) + u.Sword*300)
			exp := int64(util.RandInt(150, 450))
			dmg := util.RandInt(5, 20)
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.HP -= dmg
				if usr.HP < 0 {
					usr.HP = 0
				}
				usr.Koin += koin
				usr.Exp += exp
				usr.Inventory["daging"] += util.RandInt(1, 3)
			})
			_, err := c.Reply(fmt.Sprintf("🏹 *HUNTING*\nKamu mengalahkan *%s*!\n• 💰 +%s Koin\n• ✨ +%d EXP\n• 🥩 Dapat daging\n• ❤️ -%d HP", mob, util.FormatNumber(koin), exp, dmg))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "mining", Aliases: []string{"nambang"}, Category: "rpg", Cooldown: 20,
		Description: "Menambang batu, besi, emas, dan berlian",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			iron := util.RandInt(2, 6) * u.Pickaxe
			gold := util.RandInt(0, 3)
			diamond := 0
			if util.RandInt(1, 10) >= 8 {
				diamond = 1
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Inventory["iron"] += iron
				usr.Inventory["gold"] += gold
				usr.Inventory["diamond"] += diamond
				usr.Exp += 180
			})
			_, err := c.Reply(fmt.Sprintf("⛏️ *MINING SELESAI!*\n• ⛓️ Iron: +%d\n• 🥇 Gold: +%d\n• 💎 Diamond: +%d\n• ✨ +180 EXP", iron, gold, diamond))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "fishing", Aliases: []string{"mancing"}, Category: "rpg", Cooldown: 15,
		Description: "Memancing ikan di danau",
		Handler: func(c *bot.Context) error {
			fishes := []string{"ikan_lele", "ikan_nila", "ikan_salmon", "ikan_tuna", "ikan_hiu"}
			fish := util.PickRandom(fishes)
			qty := util.RandInt(1, 3)
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Inventory[fish] += qty
				usr.Exp += 120
			})
			_, err := c.Reply(fmt.Sprintf("🎣 *MEMANCING!*\nKamu menangkap *%d %s*! (+120 EXP)\nKetik `.sell %s` untuk menjualnya.", qty, fish, fish))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "work", Aliases: []string{"kerja"}, Category: "rpg", Cooldown: 15,
		Description: "Bekerja untuk mendapatkan gaji koin",
		Handler: func(c *bot.Context) error {
			jobs := []string{"Programmer Go", "Barista", "Kurir", "Koki", "Desainer", "Streamer"}
			pay := int64(util.RandInt(1500, 5000))
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) {
				u.Koin += pay
				u.Exp += 100
			})
			_, err := c.Reply(fmt.Sprintf("💼 Kamu bekerja sebagai *%s* dan mendapat gaji *+%s Koin*!", util.PickRandom(jobs), util.FormatNumber(pay)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "heal", Category: "rpg", Description: "Pulihkan HP menggunakan potion atau 500 koin",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.HP >= u.MaxHP {
				_, err := c.Reply("❤️ HP kamu sudah penuh!")
				return err
			}
			if u.Inventory["potion"] > 0 {
				c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
					usr.Inventory["potion"]--
					usr.HP = usr.MaxHP
				})
				_, err := c.Reply("🧪 Kamu minum 1 Potion! HP pulih penuh!")
				return err
			}
			if u.Koin < 500 {
				_, err := c.Reply("❌ Tidak ada potion dan koin kurang dari 500.")
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Koin -= 500
				usr.HP = usr.MaxHP
			})
			_, err := c.Reply("🏥 Kamu berobat seharga 500 Koin! HP pulih penuh!")
			return err
		},
	})

	r.Register(bot.Command{
		Name: "shop", Aliases: []string{"toko"}, Category: "rpg", Description: "Lihat daftar barang di toko RPG",
		Handler: func(c *bot.Context) error {
			txt := "🏪 *TOKO RPG NEKONYAN*\n━━━━━━━━━━━━━━━━━━━━\n" +
				"• `potion` — 500 Koin (Pulihkan HP)\n" +
				"• `sword` — 5.000 Koin (Upgrade Sword +1)\n" +
				"• `armor` — 5.000 Koin (Upgrade Armor +1)\n" +
				"• `pickaxe` — 4.000 Koin (Upgrade Pickaxe +1)\n" +
				"• `rod` — 4.000 Koin (Upgrade Fishing Rod +1)\n\n" +
				"Cara beli: `.buy <item>`\nCara jual loot: `.sell <item>` (iron, gold, diamond, daging, ikan_*)"
			_, err := c.Reply(txt)
			return err
		},
	})

	r.Register(bot.Command{
		Name: "buy", Aliases: []string{"beli"}, Category: "rpg", Description: "Beli item atau upgrade di toko (.buy potion)",
		Handler: func(c *bot.Context) error {
			item := strings.ToLower(strings.TrimSpace(c.Text))
			prices := map[string]int64{"potion": 500, "sword": 5000, "armor": 5000, "pickaxe": 4000, "rod": 4000}
			price, ok := prices[item]
			if !ok {
				_, err := c.Reply("❌ Item tidak ada di toko. Ketik `.shop`.")
				return err
			}
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Koin < price {
				_, err := c.Reply("❌ Koin tidak cukup!")
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Koin -= price
				switch item {
				case "potion":
					usr.Inventory["potion"]++
				case "sword":
					usr.Sword++
					usr.Attack += 10
				case "armor":
					usr.Armor++
					usr.Defense += 8
					usr.MaxHP += 25
				case "pickaxe":
					usr.Pickaxe++
				case "rod":
					usr.FishingRod++
				}
			})
			_, err := c.Reply(fmt.Sprintf("✅ Berhasil membeli/upgrade *%s* seharga *%s Koin*!", item, util.FormatNumber(price)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "sell", Aliases: []string{"jual"}, Category: "rpg", Description: "Jual semua item tertentu dari tas (.sell iron)",
		Handler: func(c *bot.Context) error {
			item := strings.ToLower(strings.TrimSpace(c.Text))
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			qty := u.Inventory[item]
			if qty <= 0 {
				_, err := c.Reply("❌ Kamu tidak memiliki item *" + item + "*.")
				return err
			}
			unitPrice := int64(300)
			switch item {
			case "iron":
				unitPrice = 250
			case "gold":
				unitPrice = 1200
			case "diamond":
				unitPrice = 5000
			case "daging":
				unitPrice = 400
			case "ikan_hiu":
				unitPrice = 2500
			}
			total := int64(qty) * unitPrice
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				delete(usr.Inventory, item)
				usr.Koin += total
			})
			_, err := c.Reply(fmt.Sprintf("💰 Berhasil menjual *%d %s* seharga *%s Koin*!", qty, item, util.FormatNumber(total)))
			return err
		},
	})

	// Bank system
	r.Register(bot.Command{
		Name: "deposit", Aliases: []string{"nabung", "dep"}, Category: "rpg", Description: "Simpan koin ke bank (.deposit 5000)",
		Handler: func(c *bot.Context) error {
			amt, err := strconv.ParseInt(strings.TrimSpace(c.Text), 10, 64)
			if err != nil || amt <= 0 {
				_, err := c.Reply("❌ Contoh: `.deposit 5000`")
				return err
			}
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Koin < amt {
				_, err := c.Reply("❌ Koin di dompet tidak cukup!")
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Koin -= amt
				usr.Bank += amt
			})
			_, err = c.Reply(fmt.Sprintf("🏦 Berhasil menyimpan *%s Koin* ke Bank!", util.FormatNumber(amt)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "withdraw", Aliases: []string{"tarik", "wd"}, Category: "rpg", Description: "Tarik koin dari bank (.withdraw 5000)",
		Handler: func(c *bot.Context) error {
			amt, err := strconv.ParseInt(strings.TrimSpace(c.Text), 10, 64)
			if err != nil || amt <= 0 {
				_, err := c.Reply("❌ Contoh: `.withdraw 5000`")
				return err
			}
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Bank < amt {
				_, err := c.Reply("❌ Saldo Bank tidak cukup!")
				return err
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.Bank -= amt
				usr.Koin += amt
			})
			_, err = c.Reply(fmt.Sprintf("💸 Berhasil menarik *%s Koin* dari Bank!", util.FormatNumber(amt)))
			return err
		},
	})

	r.Register(bot.Command{
		Name: "rob", Aliases: []string{"maling"}, Category: "rpg", IsGroup: true, Cooldown: 60,
		Description: "Coba merampok koin di dompet member lain (.rob @user)",
		Handler: func(c *bot.Context) error {
			ts := c.TargetJIDs()
			if len(ts) == 0 {
				_, err := c.Reply("❌ Tag target! Contoh: `.rob @user`")
				return err
			}
			target := ts[0].String()
			tu := c.DB.GetUser(target, "")
			if tu.Koin < 500 {
				_, err := c.Reply("😅 Target terlalu miskin untuk dirampok!")
				return err
			}
			if util.RandInt(1, 100) <= 45 {
				stolen := tu.Koin / 5
				if stolen > 10000 {
					stolen = 10000
				}
				c.DB.UpdateUser(target, func(u *database.User) { u.Koin -= stolen })
				c.DB.UpdateUser(c.SenderStr, func(u *database.User) { u.Koin += stolen })
				_, err := c.ReplyMentions(fmt.Sprintf("🦹 Berhasil merampok *%s Koin* dari @%s!", util.FormatNumber(stolen), ts[0].User), []string{target})
				return err
			}
			fine := int64(1000)
			c.DB.UpdateUser(c.SenderStr, func(u *database.User) {
				u.Koin -= fine
				if u.Koin < 0 {
					u.Koin = 0
				}
			})
			_, err := c.Reply(fmt.Sprintf("🚔 Ketahuan polisi! Kamu didenda *%s Koin*! (Tip: simpan koin di `.deposit` biar aman)", util.FormatNumber(fine)))
			return err
		},
	})
	_ = time.Now()
}
