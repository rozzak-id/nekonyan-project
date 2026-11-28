package plugins

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/polymorfa/hypermeow/types"
	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/config"
)

type menfessSession struct {
	ID        string
	FromJID   string
	FromAlias string
	ToJID     string
	Message   string
	CreatedAt time.Time
	Revealed  bool
}

var (
	menfessMu      sync.RWMutex
	menfessByUser  = map[string]*menfessSession{} // recipientJID -> latest active session
	menfessByFrom  = map[string]*menfessSession{} // senderJID -> latest sent session
	menfessBlocked = map[string]bool{}            // jid -> opt-out from receiving menfess
	menfessAlias   = map[string]string{}          // jid -> custom alias
)

func registerMenfess(r *bot.Router) {
	r.Register(bot.Command{
		Name:        "menfess",
		Aliases:     []string{"confess", "menfes"},
		Category:    "menfess",
		IsPrivate:   true,
		Cooldown:    10,
		Description: "Kirim pesan rahasia anonim (.menfess 628xxx|nama samaran|pesan)",
		Handler: func(c *bot.Context) error {
			parts := strings.SplitN(c.Text, "|", 3)
			if len(parts) < 2 {
				_, err := c.Reply("Format: *.menfess 628xxx|pesan* atau *.menfess 628xxx|samaran|pesan*")
				return err
			}
			phone := config.NormalizePhone(parts[0])
			if len(phone) < 9 {
				_, err := c.Reply("Nomor tujuan tidak valid.")
				return err
			}
			targetJID := types.NewJID(phone, types.DefaultUserServer)
			alias := "Seseorang"
			var msgText string
			if len(parts) == 3 {
				alias = strings.TrimSpace(parts[1])
				msgText = strings.TrimSpace(parts[2])
			} else {
				menfessMu.RLock()
				if a := menfessAlias[c.SenderStr]; a != "" {
					alias = a
				}
				menfessMu.RUnlock()
				msgText = strings.TrimSpace(parts[1])
			}
			if msgText == "" {
				_, err := c.Reply("Pesan menfess tidak boleh kosong.")
				return err
			}

			menfessMu.RLock()
			blocked := menfessBlocked[targetJID.String()]
			menfessMu.RUnlock()
			if blocked {
				_, err := c.Reply("Penerima menonaktifkan penerimaan menfess.")
				return err
			}

			sess := &menfessSession{
				ID:        fmt.Sprintf("MF-%d", time.Now().Unix()%100000),
				FromJID:   c.SenderStr,
				FromAlias: alias,
				ToJID:     targetJID.String(),
				Message:   msgText,
				CreatedAt: time.Now(),
			}

			deliverText := fmt.Sprintf(
				"*MENFESS MASUK*\n\n"+
					"• ID: `%s`\n"+
					"• Dari: *%s*\n"+
					"• Pesan:\n%s\n\n"+
					"Balas dengan *.balas pesanmu* atau tolak dengan *.tolakmenfess*",
				sess.ID, sess.FromAlias, sess.Message,
			)
			if _, err := c.SendText(targetJID, deliverText, nil); err != nil {
				return fmt.Errorf("gagal mengirim menfess: %w", err)
			}

			menfessMu.Lock()
			menfessByUser[targetJID.String()] = sess
			menfessByFrom[c.SenderStr] = sess
			menfessMu.Unlock()

			_, err := c.Reply(fmt.Sprintf("Menfess *%s* berhasil dikirim ke *%s*.", sess.ID, phone))
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "balas",
		Aliases:     []string{"balasmenfess", "replymenfess"},
		Category:    "menfess",
		IsPrivate:   true,
		Description: "Balas menfess terakhir yang masuk (.balas pesanmu)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.balas Terima kasih ya*")
				return err
			}
			menfessMu.RLock()
			sess, ok := menfessByUser[c.SenderStr]
			menfessMu.RUnlock()
			if !ok {
				_, err := c.Reply("Tidak ada menfess aktif untuk dibalas.")
				return err
			}
			fromJID, err := types.ParseJID(sess.FromJID)
			if err != nil {
				return err
			}
			replyMsg := fmt.Sprintf("*BALASAN MENFESS %s*\n\n• Balasan:\n%s", sess.ID, c.Text)
			if _, err := c.SendText(fromJID, replyMsg, nil); err != nil {
				return err
			}
			_, err = c.Reply("Balasan menfess berhasil dikirim.")
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "cekmenfess",
		Aliases:     []string{"menfessku"},
		Category:    "menfess",
		IsPrivate:   true,
		Description: "Cek status menfess terakhir yang dikirim atau diterima",
		Handler: func(c *bot.Context) error {
			menfessMu.RLock()
			in := menfessByUser[c.SenderStr]
			out := menfessByFrom[c.SenderStr]
			menfessMu.RUnlock()
			var lines []string
			if in != nil {
				lines = append(lines, fmt.Sprintf("• Masuk: `%s` dari *%s*", in.ID, in.FromAlias))
			}
			if out != nil {
				lines = append(lines, fmt.Sprintf("• Terkirim: `%s` ke *%s*", out.ID, strings.Split(out.ToJID, "@")[0]))
			}
			if len(lines) == 0 {
				_, err := c.Reply("Belum ada riwayat menfess aktif.")
				return err
			}
			_, err := c.Reply("*STATUS MENFESS*\n\n" + strings.Join(lines, "\n"))
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "tolakmenfess",
		Category:    "menfess",
		IsPrivate:   true,
		Description: "Tolak dan akhiri sesi menfess yang masuk",
		Handler: func(c *bot.Context) error {
			menfessMu.Lock()
			sess, ok := menfessByUser[c.SenderStr]
			if ok {
				delete(menfessByUser, c.SenderStr)
			}
			menfessMu.Unlock()
			if !ok {
				_, err := c.Reply("Tidak ada menfess aktif.")
				return err
			}
			if fromJID, err := types.ParseJID(sess.FromJID); err == nil {
				_, _ = c.SendText(fromJID, fmt.Sprintf("Menfess *%s* telah ditolak oleh penerima.", sess.ID), nil)
			}
			_, err := c.Reply("Sesi menfess telah ditutup.")
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "tarikmenfess",
		Category:    "menfess",
		IsPrivate:   true,
		Description: "Batalkan sesi menfess terakhir yang kamu kirim",
		Handler: func(c *bot.Context) error {
			menfessMu.Lock()
			sess, ok := menfessByFrom[c.SenderStr]
			if ok {
				delete(menfessByFrom, c.SenderStr)
				delete(menfessByUser, sess.ToJID)
			}
			menfessMu.Unlock()
			if !ok {
				_, err := c.Reply("Tidak ada menfess terkirim untuk ditarik.")
				return err
			}
			_, err := c.Reply(fmt.Sprintf("Sesi menfess *%s* telah ditarik.", sess.ID))
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "ungkapmenfess",
		Category:    "menfess",
		IsPrivate:   true,
		Description: "Ungkap identitas asli kamu ke penerima menfess terakhir",
		Handler: func(c *bot.Context) error {
			menfessMu.Lock()
			sess, ok := menfessByFrom[c.SenderStr]
			if ok {
				sess.Revealed = true
			}
			menfessMu.Unlock()
			if !ok {
				_, err := c.Reply("Kamu belum mengirim menfess.")
				return err
			}
			if toJID, err := types.ParseJID(sess.ToJID); err == nil {
				_, _ = c.SendText(toJID, fmt.Sprintf("*UNGKAP MENFESS %s*\n\nPengirim menfess adalah *%s* - wa.me/%s", sess.ID, c.PushName, c.Sender.User), nil)
			}
			_, err := c.Reply("Identitas kamu sudah diungkap ke penerima.")
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "samaranmenfess",
		Category:    "menfess",
		Description: "Atur nama samaran default untuk menfess",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("Contoh: *.samaranmenfess Pengagum Rahasia*")
				return err
			}
			menfessMu.Lock()
			menfessAlias[c.SenderStr] = c.Text
			menfessMu.Unlock()
			_, err := c.Reply(fmt.Sprintf("Nama samaran menfess diatur ke *%s*.", c.Text))
			return err
		},
	})

	r.Register(bot.Command{
		Name:        "blokmenfess",
		Category:    "menfess",
		Description: "Aktifkan atau matikan blokir penerimaan menfess",
		Handler: func(c *bot.Context) error {
			menfessMu.Lock()
			menfessBlocked[c.SenderStr] = !menfessBlocked[c.SenderStr]
			state := menfessBlocked[c.SenderStr]
			menfessMu.Unlock()
			if state {
				_, err := c.Reply("Penerimaan menfess *DIBLOKIR*.")
				return err
			}
			_, err := c.Reply("Penerimaan menfess *DIAKTIFKAN* kembali.")
			return err
		},
	})
}
