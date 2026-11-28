package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	"google.golang.org/protobuf/proto"

	"nekonyan-project/internal/config"
	"nekonyan-project/internal/database"
)

type Context struct {
	Engine    *Engine
	Client    *whatsmeow.Client
	Event     *events.Message
	Cfg       *config.Config
	DB        *database.DB
	Chat      types.JID
	Sender    types.JID
	SenderStr string
	PushName  string
	IsGroup   bool
	IsFromMe  bool
	Body      string
	Prefix    string
	Command   string
	Args      []string
	Text      string // strings.Join(Args, " ")
	Quoted    *waE2E.ContextInfo
	Ctx       context.Context
}

func (c *Context) IsOwner() bool {
	if c.IsFromMe {
		return true
	}
	num := config.NormalizePhone(c.Sender.User)
	if c.Cfg.IsOwnerNumber(num) || c.DB.IsExtraOwner(num) {
		return true
	}
	// Also check SenderAlt if LID is used
	if c.Event != nil && !c.Event.Info.SenderAlt.IsEmpty() {
		alt := config.NormalizePhone(c.Event.Info.SenderAlt.User)
		if c.Cfg.IsOwnerNumber(alt) || c.DB.IsExtraOwner(alt) {
			return true
		}
	}
	return false
}

func (c *Context) IsPremium() bool {
	if c.IsOwner() {
		return true
	}
	u := c.DB.GetUser(c.SenderStr, c.PushName)
	return u.Premium
}

func (c *Context) IsAdmin() bool {
	if !c.IsGroup {
		return false
	}
	if c.IsOwner() {
		return true
	}
	info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
	if err != nil {
		return false
	}
	for _, p := range info.Participants {
		if p.JID.User == c.Sender.User || (c.Event != nil && !c.Event.Info.SenderAlt.IsEmpty() && p.JID.User == c.Event.Info.SenderAlt.User) {
			return p.IsAdmin || p.IsSuperAdmin
		}
	}
	return false
}

func (c *Context) IsBotAdmin() bool {
	if !c.IsGroup || c.Client.Store.ID == nil {
		return false
	}
	info, err := c.Client.GetGroupInfo(c.Ctx, c.Chat)
	if err != nil {
		return false
	}
	botUser := c.Client.Store.ID.User
	botLID := c.Client.Store.LID.User
	for _, p := range info.Participants {
		if p.JID.User == botUser || (botLID != "" && p.JID.User == botLID) {
			return p.IsAdmin || p.IsSuperAdmin
		}
	}
	return false
}

func (c *Context) Reply(text string) (*whatsmeow.SendResponse, error) {
	return c.ReplyMentions(text, nil)
}

func (c *Context) ReplyMentions(text string, mentions []string) (*whatsmeow.SendResponse, error) {
	ctxInfo := &waE2E.ContextInfo{
		StanzaID:      proto.String(c.Event.Info.ID),
		Participant:   proto.String(c.Event.Info.Sender.String()),
		QuotedMessage: c.Event.Message,
	}
	if len(mentions) > 0 {
		ctxInfo.MentionedJID = mentions
	}
	msg := &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text:        proto.String(text),
			ContextInfo: ctxInfo,
		},
	}
	resp, err := c.Client.SendMessage(c.Ctx, c.Chat, msg)
	return &resp, err
}

func (c *Context) SendText(to types.JID, text string, mentions []string) (*whatsmeow.SendResponse, error) {
	msg := &waE2E.Message{
		ExtendedTextMessage: &waE2E.ExtendedTextMessage{
			Text: proto.String(text),
		},
	}
	if len(mentions) > 0 {
		msg.ExtendedTextMessage.ContextInfo = &waE2E.ContextInfo{
			MentionedJID: mentions,
		}
	}
	resp, err := c.Client.SendMessage(c.Ctx, to, msg)
	return &resp, err
}

func (c *Context) React(emoji string) {
	if c.Event == nil {
		return
	}
	msg := c.Client.BuildReaction(c.Chat, c.Sender, c.Event.Info.ID, emoji)
	_, _ = c.Client.SendMessage(c.Ctx, c.Chat, msg)
}

func (c *Context) DeleteMsg() error {
	if c.Event == nil {
		return nil
	}
	revoke := c.Client.BuildRevoke(c.Chat, c.Sender, c.Event.Info.ID)
	_, err := c.Client.SendMessage(c.Ctx, c.Chat, revoke)
	return err
}

func (c *Context) SendImage(data []byte, caption string) error {
	up, err := c.Client.Upload(c.Ctx, data, whatsmeow.MediaImage)
	if err != nil {
		return err
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		mime = "image/jpeg"
	}
	msg := &waE2E.Message{
		ImageMessage: &waE2E.ImageMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String(mime),
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(data))),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(c.Event.Info.ID),
				Participant:   proto.String(c.Event.Info.Sender.String()),
				QuotedMessage: c.Event.Message,
			},
		},
	}
	_, err = c.Client.SendMessage(c.Ctx, c.Chat, msg)
	return err
}

func (c *Context) SendVideo(data []byte, caption string) error {
	up, err := c.Client.Upload(c.Ctx, data, whatsmeow.MediaVideo)
	if err != nil {
		return err
	}
	msg := &waE2E.Message{
		VideoMessage: &waE2E.VideoMessage{
			Caption:       proto.String(caption),
			Mimetype:      proto.String("video/mp4"),
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(data))),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(c.Event.Info.ID),
				Participant:   proto.String(c.Event.Info.Sender.String()),
				QuotedMessage: c.Event.Message,
			},
		},
	}
	_, err = c.Client.SendMessage(c.Ctx, c.Chat, msg)
	return err
}

func (c *Context) SendAudio(data []byte, ptt bool) error {
	up, err := c.Client.Upload(c.Ctx, data, whatsmeow.MediaAudio)
	if err != nil {
		return err
	}
	mime := "audio/mpeg"
	if ptt {
		mime = "audio/ogg; codecs=opus"
	}
	msg := &waE2E.Message{
		AudioMessage: &waE2E.AudioMessage{
			Mimetype:      proto.String(mime),
			PTT:           proto.Bool(ptt),
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(data))),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(c.Event.Info.ID),
				Participant:   proto.String(c.Event.Info.Sender.String()),
				QuotedMessage: c.Event.Message,
			},
		},
	}
	_, err = c.Client.SendMessage(c.Ctx, c.Chat, msg)
	return err
}

func (c *Context) SendSticker(webpData []byte) error {
	up, err := c.Client.Upload(c.Ctx, webpData, whatsmeow.MediaImage)
	if err != nil {
		return err
	}
	msg := &waE2E.Message{
		StickerMessage: &waE2E.StickerMessage{
			Mimetype:      proto.String("image/webp"),
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(webpData))),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(c.Event.Info.ID),
				Participant:   proto.String(c.Event.Info.Sender.String()),
				QuotedMessage: c.Event.Message,
			},
		},
	}
	_, err = c.Client.SendMessage(c.Ctx, c.Chat, msg)
	return err
}

func (c *Context) SendDocument(data []byte, fileName, mime, caption string) error {
	up, err := c.Client.Upload(c.Ctx, data, whatsmeow.MediaDocument)
	if err != nil {
		return err
	}
	if mime == "" {
		mime = "application/octet-stream"
	}
	msg := &waE2E.Message{
		DocumentMessage: &waE2E.DocumentMessage{
			FileName:      proto.String(fileName),
			Title:         proto.String(fileName),
			Caption:       proto.String(caption),
			Mimetype:      proto.String(mime),
			URL:           proto.String(up.URL),
			DirectPath:    proto.String(up.DirectPath),
			MediaKey:      up.MediaKey,
			FileEncSHA256: up.FileEncSHA256,
			FileSHA256:    up.FileSHA256,
			FileLength:    proto.Uint64(uint64(len(data))),
			ContextInfo: &waE2E.ContextInfo{
				StanzaID:      proto.String(c.Event.Info.ID),
				Participant:   proto.String(c.Event.Info.Sender.String()),
				QuotedMessage: c.Event.Message,
			},
		},
	}
	_, err = c.Client.SendMessage(c.Ctx, c.Chat, msg)
	return err
}

// DownloadMedia downloads media from current message or quoted message.
// Returns (bytes, mediaType ["image","video","audio","sticker","document"], error).
func (c *Context) DownloadMedia() ([]byte, string, error) {
	m := c.Event.Message
	if data, kind, ok, err := c.downloadFromMsg(m); ok {
		return data, kind, err
	}
	if c.Quoted != nil && c.Quoted.QuotedMessage != nil {
		if data, kind, ok, err := c.downloadFromMsg(c.Quoted.QuotedMessage); ok {
			return data, kind, err
		}
	}
	return nil, "", fmt.Errorf("tidak ada media pada pesan atau pesan yang dibalas")
}

func (c *Context) downloadFromMsg(m *waE2E.Message) ([]byte, string, bool, error) {
	if m == nil {
		return nil, "", false, nil
	}
	// Unwrap ViewOnce if present
	if vo := m.GetViewOnceMessage(); vo != nil && vo.Message != nil {
		m = vo.Message
	} else if vo2 := m.GetViewOnceMessageV2(); vo2 != nil && vo2.Message != nil {
		m = vo2.Message
	} else if vo2e := m.GetViewOnceMessageV2Extension(); vo2e != nil && vo2e.Message != nil {
		m = vo2e.Message
	}
	if img := m.GetImageMessage(); img != nil {
		b, err := c.Client.Download(c.Ctx, img)
		return b, "image", true, err
	}
	if vid := m.GetVideoMessage(); vid != nil {
		b, err := c.Client.Download(c.Ctx, vid)
		return b, "video", true, err
	}
	if aud := m.GetAudioMessage(); aud != nil {
		b, err := c.Client.Download(c.Ctx, aud)
		return b, "audio", true, err
	}
	if stk := m.GetStickerMessage(); stk != nil {
		b, err := c.Client.Download(c.Ctx, stk)
		return b, "sticker", true, err
	}
	if doc := m.GetDocumentMessage(); doc != nil {
		b, err := c.Client.Download(c.Ctx, doc)
		return b, "document", true, err
	}
	return nil, "", false, nil
}

func (c *Context) MentionedJIDs() []string {
	if c.Quoted != nil && len(c.Quoted.MentionedJID) > 0 {
		return c.Quoted.MentionedJID
	}
	return nil
}

func (c *Context) TargetJIDs() []types.JID {
	var out []types.JID
	seen := map[string]bool{}
	for _, s := range c.MentionedJIDs() {
		if jid, err := types.ParseJID(s); err == nil && !seen[jid.String()] {
			seen[jid.String()] = true
			out = append(out, jid)
		}
	}
	if len(out) == 0 && c.Quoted != nil && c.Quoted.GetParticipant() != "" {
		if jid, err := types.ParseJID(c.Quoted.GetParticipant()); err == nil {
			out = append(out, jid)
		}
	}
	if len(out) == 0 && len(c.Args) > 0 {
		for _, a := range c.Args {
			num := config.NormalizePhone(a)
			if len(num) >= 8 {
				jid := types.NewJID(num, types.DefaultUserServer)
				if !seen[jid.String()] {
					seen[jid.String()] = true
					out = append(out, jid)
				}
			}
		}
	}
	return out
}

func (c *Context) QuotedText() string {
	if c.Quoted == nil || c.Quoted.QuotedMessage == nil {
		return ""
	}
	return ExtractText(c.Quoted.QuotedMessage)
}

func ExtractText(m *waE2E.Message) string {
	if m == nil {
		return ""
	}
	if s := m.GetConversation(); s != "" {
		return s
	}
	if ext := m.GetExtendedTextMessage(); ext != nil {
		return ext.GetText()
	}
	if img := m.GetImageMessage(); img != nil {
		return img.GetCaption()
	}
	if vid := m.GetVideoMessage(); vid != nil {
		return vid.GetCaption()
	}
	if doc := m.GetDocumentMessage(); doc != nil {
		return doc.GetCaption()
	}
	if resp := m.GetInteractiveResponseMessage(); resp != nil {
		if nf := resp.GetNativeFlowResponseMessage(); nf != nil && nf.GetParamsJSON() != "" {
			var payload struct {
				ID string `json:"id"`
			}
			if err := json.Unmarshal([]byte(nf.GetParamsJSON()), &payload); err == nil && payload.ID != "" {
				return payload.ID
			}
		}
		if b := resp.GetBody(); b != nil && b.GetText() != "" {
			return b.GetText()
		}
	}
	if br := m.GetButtonsResponseMessage(); br != nil {
		if br.GetSelectedButtonID() != "" {
			return br.GetSelectedButtonID()
		}
		return br.GetSelectedDisplayText()
	}
	if lr := m.GetListResponseMessage(); lr != nil {
		if sr := lr.GetSingleSelectReply(); sr != nil && sr.GetSelectedRowID() != "" {
			return sr.GetSelectedRowID()
		}
		return lr.GetTitle()
	}
	if tr := m.GetTemplateButtonReplyMessage(); tr != nil {
		if tr.GetSelectedID() != "" {
			return tr.GetSelectedID()
		}
		return tr.GetSelectedDisplayText()
	}
	if vo := m.GetViewOnceMessage(); vo != nil {
		return ExtractText(vo.GetMessage())
	}
	if vo2 := m.GetViewOnceMessageV2(); vo2 != nil {
		return ExtractText(vo2.GetMessage())
	}
	return ""
}

func ExtractContextInfo(m *waE2E.Message) *waE2E.ContextInfo {
	if m == nil {
		return nil
	}
	if ext := m.GetExtendedTextMessage(); ext != nil {
		return ext.GetContextInfo()
	}
	if img := m.GetImageMessage(); img != nil {
		return img.GetContextInfo()
	}
	if vid := m.GetVideoMessage(); vid != nil {
		return vid.GetContextInfo()
	}
	if aud := m.GetAudioMessage(); aud != nil {
		return aud.GetContextInfo()
	}
	if stk := m.GetStickerMessage(); stk != nil {
		return stk.GetContextInfo()
	}
	if doc := m.GetDocumentMessage(); doc != nil {
		return doc.GetContextInfo()
	}
	return nil
}

func (c *Context) WithTimeout(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Ctx, d)
}
