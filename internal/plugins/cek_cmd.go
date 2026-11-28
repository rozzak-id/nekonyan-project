package plugins

import (
	"fmt"
	"math/rand"

	"nekonyan-project/internal/bot"
)

type cekSpec struct {
	name  string
	label string
	emoji string
	hi    string
	mid   string
	lo    string
}

func registerCek(r *bot.Router) {
	specs := []cekSpec{
		{"cekbaik", "kebaikan", "😇", "Malaikat tanpa sayap!", "Lumayan baik kok~", "Agak jahil ya hehe"},
		{"cekberat", "berat ideal", "⚖️", "Proporsional banget!", "Cukup seimbang~", "Perlu jaga pola makan!"},
		{"cekbucin", "kebucinan", "💘", "Bucin akut stadium akhir!", "Lumayan bucin nih~", "Dingin kayak kulkas 2 pintu"},
		{"cekcantik", "kecantikan", "👸", "Cantik banget kayak bidadari!", "Manis dan cantik~", "Tetep cantik kok!"},
		{"cekcreative", "kreativitas", "🎨", "Otak penuh ide brilian!", "Cukup kreatif!", "Butuh kopi biar ada ide"},
		{"cekcupu", "kecupuan", "🤓", "Cupu maksimal haha!", "Sedikit cupu tapi imut", "Gak cupu, keren banget!"},
		{"cekfemboy", "femboy", "🎀", "Femboy sejati!", "Ada aura cute-nya~", "Macho abis!"},
		{"cekgabut", "kegabutan", "🥱", "Gabut tingkat dewa!", "Lumayan gabut nih", "Sibuk banget kayak CEO"},
		{"cekgacha", "kehokian gacha", "🎰", "AUTO SSR / *5!", "Lumayan dapat SR", "Ampas terus, sabar ya"},
		{"cekgamer", "jiwa gamer", "🎮", "Pro player sejati!", "Gamer kasual santai", "Jarang main game"},
		{"cekganteng", "kegantengan", "😎", "Ganteng maksimal bikin meleleh!", "Lumayan ganteng~", "Manis dan berkharisma!"},
		{"cekgila", "kegilaan", "🤪", "Gila beneran nih orang!", "Agak random dikit", "Waras 100%"},
		{"cekhoki", "kehokian", "🍀", "Hoki seumur hidup!", "Lumayan beruntung", "Lagi kurang hoki hari ini"},
		{"cekimut", "keimutan", "🐱", "Imut banget pengen cubit!", "Gemes-gemes gimana gitu~", "Keren daripada imut"},
		{"cekintrovert", "introvert", "🎧", "Introvert garis keras!", "Ambivert seimbang", "Ekstrovert banget!"},
		{"cekjahat", "kejahatan", "😈", "Villain utama anime!", "Sedikit usil doang", "Hati selembut sutra"},
		{"cekjodoh", "kecocokan jodoh", "💍", "Jodoh dunia akhirat!", "Cocok banget, gas!", "Mungkin lebih cocok jadi teman"},
		{"cekjomblo", "aura jomblo", "💔", "Jomblo abadi nih kayaknya!", "Sebentar lagi taken!", "Aura orang taken!"},
		{"cekkarma", "karma baik", "☯️", "Karma baik melimpah!", "Seimbang antara baik & buruk", "Hati-hati karma~"},
		{"cekkaya", "potensi kaya", "💰", "Calon sultan triliuner!", "Rezeki lancar jaya!", "Semangat kerja keras!"},
		{"cekkece", "kekeceaan", "🔥", "Kece badai gak ada obat!", "Cukup kece!", "Simple tapi elegan"},
		{"cekkepribadian", "skor kepribadian", "🧠", "Kepribadian emas!", "Menyenangkan diajak ngobrol", "Unik dan misterius"},
		{"cekkpopers", "jiwa kpopers", "🫰", "Stan sejati hafal semua bias!", "Suka denger lagunya aja", "Bukan anak K-Pop"},
		{"ceklapar", "tingkat lapar", "🍜", "Lapar banget, makan sana!", "Agak keroncongan", "Masih kenyang kok"},
		{"cekmalas", "kemalasan", "🛌", "Kaum rebahan sejati!", "Kadang rajin kadang malas", "Rajin banget panutan!"},
		{"cekmesum", "kemesuman", "😳", "Waduh tobat bang!", "Sedikit nakal pikirannya", "Polos suci bersih!"},
		{"cekngantuk", "rasa ngantuk", "😴", "Tidur sana udah ngantuk berat!", "Mulai nguap-nguap", "Segar bugar melek 100%"},
		{"cekotaku", "level otaku", "🎌", "Otaku garis keras!", "Suka nonton anime santai", "Normies sejati"},
		{"cekoverpower", "tingkat OP", "⚡", "Overpower level dewa!", "Cukup kuat di party", "Butuh leveling lagi"},
		{"cekpelit", "kepelitan", "🪙", "Pelit banget kayak Mr. Krabs!", "Hemat pangkal kaya", "Dermawan suka traktir!"},
		{"cekpintar", "kepintaran", "📚", "Jenius IQ 200!", "Pintar dan cepat tanggap", "Perlu belajar sedikit lagi"},
		{"cekprocastinator", "tukang tunda", "⏰", "Deadline adalah jalan ninjaku!", "Kadang suka menunda", "Tepat waktu banget!"},
		{"cekpsikopat", "aura psikopat", "🔪", "Serem banget auranya!", "Cuma suka dark jokes", "Ramah dan penyayang"},
		{"cekrezeki", "kelancaran rezeki", "✨", "Rezeki mengalir deras!", "Cukup dan berkah", "Tetap ikhtiar dan doa!"},
		{"ceksabar", "kesabaran", "🧘", "Sabar seluas samudra!", "Cukup sabar", "Gampang emosi nih"},
		{"ceksetia", "kesetiaan", "💖", "Setia sampai mati!", "Cukup setia kok", "Hati-hati gampang oleng"},
		{"ceksexy", "daya tarik", "💃", "Pesona tak terbantahkan!", "Menarik dan memikat", "Pesona kalem"},
		{"ceksial", "kesialan", "🌧️", "Lagi apes banget hari ini!", "Biasa aja kok", "Bebas dari sial!"},
		{"ceksisaumur", "vitalitas umur", "⏳", "Panjang umur dan sehat selalu!", "Sehat bugar!", "Jaga kesehatan ya!"},
		{"ceksocmed", "kecanduan sosmed", "📱", "Scroll HP 24 jam nonstop!", "Aktif sewajarnya", "Jarang buka sosmed"},
		{"cektinggi", "aura tinggi", "📏", "Tinggi kayak model!", "Tinggi rata-rata ideal", "Imut-imut pendek lucu"},
		{"cektsundere", "tsundere", "💢", "B-bukan berarti aku peduli ya! Baka!", "Sedikit gengsian", "Jujur apa adanya"},
		{"cekumur", "jiwa muda", "🎂", "Awet muda selamanya!", "Dewasa dan bijaksana", "Jiwa tua bijak"},
		{"cekwibu", "kewibuan", "🍥", "Wibu bau bawang level maksimal!", "Wibu santai", "Bukan wibu"},
		{"cekyandere", "yandere", "🖤", "Cuma boleh lihat aku seorang!", "Agak posesif dikit", "Santai tidak posesif"},
	}

	for _, sp := range specs {
		spec := sp
		r.Register(bot.Command{
			Name:        spec.name,
			Category:    "cek",
			Cooldown:    3,
			Description: "Cek tingkat " + spec.label + " kamu atau teman",
			Handler: func(c *bot.Context) error {
				pct := rand.Intn(101)
				desc := spec.lo
				if pct >= 75 {
					desc = spec.hi
				} else if pct >= 40 {
					desc = spec.mid
				}
				target := c.SenderStr
				targetUser := c.Sender.User
				if ts := c.TargetJIDs(); len(ts) > 0 {
					target = ts[0].String()
					targetUser = ts[0].User
				}
				txt := fmt.Sprintf("%s *%s*\n\nTarget: @%s\nTingkat %s: *%d%%*\n```%s```",
					spec.emoji, spec.name, targetUser, spec.label, pct, desc)
				_, err := c.ReplyMentions(txt, []string{target})
				return err
			},
		})
	}

	// Special cek commands (cekowner, cekprem, cekpartner)
	r.Register(bot.Command{
		Name: "cekowner", Category: "cek", Description: "Cek apakah kamu Owner bot",
		Handler: func(c *bot.Context) error {
			if c.IsOwner() {
				_, err := c.Reply("👑 Ya, kamu adalah *Owner* bot ini!")
				return err
			}
			_, err := c.Reply("👤 Kamu bukan Owner bot.")
			return err
		},
	})
	r.Register(bot.Command{
		Name: "cekprem", Category: "cek", Description: "Cek status Premium kamu",
		Handler: func(c *bot.Context) error {
			if c.IsPremium() {
				_, err := c.Reply("💎 Kamu adalah member *Premium*!")
				return err
			}
			_, err := c.Reply("👤 Status kamu saat ini: *Free User*.")
			return err
		},
	})
	r.Register(bot.Command{
		Name: "cekpartner", Aliases: []string{"cekpacar"}, Category: "cek", Description: "Cek pasangan kamu di bot",
		Handler: func(c *bot.Context) error {
			u := c.DB.GetUser(c.SenderStr, c.PushName)
			if u.Partner == "" {
				_, err := c.Reply("💔 Kamu masih jomblo! Ketik `.tembak @user` untuk nembak seseorang.")
				return err
			}
			_, err := c.ReplyMentions(fmt.Sprintf("💑 Pasangan kamu adalah @%s! Langgeng terus ya~ 💖", u.Partner[:len(u.Partner)-len("@s.whatsapp.net")]), []string{u.Partner})
			return err
		},
	})
}
