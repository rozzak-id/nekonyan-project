package bot

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/media"
	"nekonyan-project/internal/util"
)

var (
	urlRegex   = regexp.MustCompile(`(?i)(https?://[^\s]+|www\.[^\s]+)`)
	waGCLinkRe = regexp.MustCompile(`(?i)chat\.whatsapp\.com/[A-Za-z0-9]{15,}`)

	defaultToxicWords = []string{
		"anjing", "bangsat", "kontol", "memek", "ngentot", "jancok", "asu", "bajingan", "tolol", "goblok",
	}

	spamMu      sync.Mutex
	spamTracker = map[string][]time.Time{}
)

// RegisterProtectionHooks installs all passive listeners (AFK, Group Protection, AutoReply, AutoSticker).
func RegisterProtectionHooks(r *Router) {
	// 1. AFK listener
	r.RegisterPassive(func(c *Context) bool {
		// If sender was AFK, welcome them back
		u := c.DB.GetUser(c.SenderStr, c.PushName)
		if u.AFK {
			dur := util.FormatDuration(time.Since(time.Unix(u.AFKTime, 0)))
			reason := u.AFKReason
			if reason == "" {
				reason = "-"
			}
			c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
				usr.AFK = false
				usr.AFKReason = ""
				usr.AFKTime = 0
			})
			_, _ = c.Reply(fmt.Sprintf("👋 Selamat datang kembali *%s*!\nKamu AFK selama *%s* (Alasan: %s)", c.PushName, dur, reason))
		}
		// Check if any mentioned user is AFK
		for _, mJID := range c.MentionedJIDs() {
			mu := c.DB.GetUser(mJID, "")
			if mu.AFK {
				dur := util.FormatDuration(time.Since(time.Unix(mu.AFKTime, 0)))
				_, _ = c.Reply(fmt.Sprintf("💤 Jangan ganggu dia! Sedang *AFK* selama *%s*\nAlasan: _%s_", dur, mu.AFKReason))
				break
			}
		}
		return false
	})

	// 2. Group protection listener
	r.RegisterPassive(func(c *Context) bool {
		if !c.IsGroup || c.IsAdmin() || c.IsOwner() {
			return false
		}
		g := c.DB.GetGroup(c.Chat.String())
		body := c.Body
		msg := c.Event.Message

		// AntiVirtex (super long message)
		if g.AntiVirtex && len(body) > 5000 {
			_ = c.DeleteMsg()
			_, _ = c.ReplyMentions(fmt.Sprintf("🚫 *AntiVirtex* — Pesan panjang dari @%s dihapus!", c.Sender.User), []string{c.SenderStr})
			return true
		}

		// AntiLinkGC
		if g.AntiLinkGC && waGCLinkRe.MatchString(body) {
			_ = c.DeleteMsg()
			_, _ = c.ReplyMentions(fmt.Sprintf("⚠️ *AntiLink WA* — @%s dilarang mengirim link grup WhatsApp!", c.Sender.User), []string{c.SenderStr})
			if g.AntiLinkKick && c.IsBotAdmin() {
				_, _ = c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, []types.JID{c.Sender}, "remove")
			}
			return true
		}

		// AntiLink All
		if g.AntiLink && urlRegex.MatchString(body) {
			_ = c.DeleteMsg()
			_, _ = c.ReplyMentions(fmt.Sprintf("⚠️ *AntiLink* — @%s dilarang mengirim link di grup ini!", c.Sender.User), []string{c.SenderStr})
			if g.AntiLinkKick && c.IsBotAdmin() {
				_, _ = c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, []types.JID{c.Sender}, "remove")
			}
			return true
		}

		// AntiToxic
		if g.AntiToxic && body != "" {
			low := strings.ToLower(body)
			words := append(defaultToxicWords, g.ToxicWords...)
			for _, w := range words {
				if w != "" && strings.Contains(low, strings.ToLower(w)) {
					_ = c.DeleteMsg()
					var warnCount int
					c.DB.UpdateGroup(c.Chat.String(), func(gr *database.Group) {
						gr.Warns[c.SenderStr]++
						warnCount = gr.Warns[c.SenderStr]
					})
					_, _ = c.ReplyMentions(fmt.Sprintf("⚠️ *AntiToxic* — @%s berkata kasar! Peringatan (%d/%d)", c.Sender.User, warnCount, g.MaxWarn), []string{c.SenderStr})
					if warnCount >= g.MaxWarn && c.IsBotAdmin() {
						_, _ = c.Client.UpdateGroupParticipants(c.Ctx, c.Chat, []types.JID{c.Sender}, "remove")
						c.DB.UpdateGroup(c.Chat.String(), func(gr *database.Group) {
							delete(gr.Warns, c.SenderStr)
						})
					}
					return true
				}
			}
		}

		// AntiSticker
		if g.AntiSticker && msg.GetStickerMessage() != nil {
			_ = c.DeleteMsg()
			return true
		}

		// AntiDocument
		if g.AntiDocument && msg.GetDocumentMessage() != nil {
			_ = c.DeleteMsg()
			return true
		}

		// AntiMedia
		if g.AntiMedia && (msg.GetImageMessage() != nil || msg.GetVideoMessage() != nil) {
			_ = c.DeleteMsg()
			return true
		}

		// AntiSpam (5 messages in 6 seconds)
		if g.AntiSpam {
			key := c.Chat.String() + ":" + c.SenderStr
			now := time.Now()
			spamMu.Lock()
			list := spamTracker[key]
			var recent []time.Time
			for _, t := range list {
				if now.Sub(t) < 6*time.Second {
					recent = append(recent, t)
				}
			}
			recent = append(recent, now)
			spamTracker[key] = recent
			spamMu.Unlock()
			if len(recent) >= 5 {
				_ = c.DeleteMsg()
				_, _ = c.ReplyMentions(fmt.Sprintf("⚠️ *AntiSpam* — @%s jangan spam ya!", c.Sender.User), []string{c.SenderStr})
				return true
			}
		}

		// AntiViewOnce
		if g.AntiViewOnce && (msg.GetViewOnceMessage() != nil || msg.GetViewOnceMessageV2() != nil) {
			if data, kind, err := c.DownloadMedia(); err == nil {
				cap := fmt.Sprintf("👁️ *AntiViewOnce* dari @%s", c.Sender.User)
				if kind == "image" {
					_ = c.SendImage(data, cap)
				} else if kind == "video" {
					_ = c.SendVideo(data, cap)
				}
			}
		}

		// AutoSticker
		if g.AutoSticker && msg.GetImageMessage() != nil && !strings.HasPrefix(strings.TrimSpace(body), c.Cfg.GetPrefix()) {
			if data, _, err := c.DownloadMedia(); err == nil {
				if webp, err := media.ImageToSticker(data, c.Cfg.Sticker.Packname, c.Cfg.Sticker.Author); err == nil {
					_ = c.SendSticker(webp)
				}
			}
		}

		// Custom AutoReply
		if len(g.AutoReplies) > 0 && body != "" {
			if ans, ok := g.AutoReplies[strings.ToLower(strings.TrimSpace(body))]; ok {
				_, _ = c.Reply(ans)
				return true
			}
		}

		return false
	})
}

func (e *Engine) handleGroupInfoEvent(ev *events.GroupInfo) {
	g := e.DB.GetGroup(ev.JID.String())
	if g.Welcome && len(ev.Join) > 0 {
		for _, jid := range ev.Join {
			txt := g.WelcomeText
			if txt == "" {
				txt = "👋 Selamat datang @%s di grup ini!\nSemoga betah ya~ 🐱✨"
			}
			msg := strings.ReplaceAll(txt, "%s", jid.User)
			msg = strings.ReplaceAll(msg, "%user%", jid.User)
			_, _ = e.SendSimpleText(ev.JID, msg, []string{jid.String()})
		}
	}
	if g.Goodbye && len(ev.Leave) > 0 {
		for _, jid := range ev.Leave {
			txt := g.GoodbyeText
			if txt == "" {
				txt = "👋 Sampai jumpa @%s! Semoga sukses selalu~"
			}
			msg := strings.ReplaceAll(txt, "%s", jid.User)
			msg = strings.ReplaceAll(msg, "%user%", jid.User)
			_, _ = e.SendSimpleText(ev.JID, msg, []string{jid.String()})
		}
	}
}
