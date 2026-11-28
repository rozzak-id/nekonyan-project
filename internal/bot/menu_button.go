package bot

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/types"
	"google.golang.org/protobuf/proto"
)

var (
	thumbOnce         sync.Once
	cachedBannerThumb []byte
)

// GetDefaultBannerThumb loads and caches the default banner thumbnail from assets/.
func GetDefaultBannerThumb() []byte {
	thumbOnce.Do(func() {
		candidates := []string{
			filepath.Join("assets", "nekonyan_banner_thumb.jpg"),
			filepath.Join("assets", "banner.jpg"),
			filepath.Join("assets", "thumb.jpg"),
		}
		for _, p := range candidates {
			if data, err := os.ReadFile(p); err == nil && len(data) > 0 {
				cachedBannerThumb = data
				return
			}
		}
	})
	return cachedBannerThumb
}

type ListRow struct {
	Header      string `json:"header,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	ID          string `json:"id"`
}

type ListSection struct {
	Title          string    `json:"title"`
	HighlightLabel string    `json:"highlight_label,omitempty"`
	Rows           []ListRow `json:"rows"`
}

type MenuButton struct {
	ctx      *Context
	title    string
	subtitle string
	body     string
	footer   string
	mode     string
	thumb    []byte
	image    []byte
	buttons  []*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton
}

func NewMenuButton(c *Context) *MenuButton {
	return &MenuButton{ctx: c}
}

func (mb *MenuButton) SetTitle(v string) *MenuButton {
	mb.title = v
	return mb
}

func (mb *MenuButton) SetSubtitle(v string) *MenuButton {
	mb.subtitle = v
	return mb
}

func (mb *MenuButton) SetBody(v string) *MenuButton {
	mb.body = v
	return mb
}

func (mb *MenuButton) SetFooter(v string) *MenuButton {
	mb.footer = v
	return mb
}

func (mb *MenuButton) SetMode(v string) *MenuButton {
	mb.mode = v
	return mb
}

func (mb *MenuButton) SetThumbnail(buf []byte) *MenuButton {
	mb.thumb = buf
	return mb
}

func (mb *MenuButton) SetImage(buf []byte) *MenuButton {
	mb.image = buf
	return mb
}

func (mb *MenuButton) UseDefaultThumb() *MenuButton {
	mb.thumb = GetDefaultBannerThumb()
	return mb
}

func (mb *MenuButton) AddButton(text, id string) *MenuButton {
	params, _ := json.Marshal(map[string]string{
		"display_text": text,
		"id":           id,
	})
	mb.buttons = append(mb.buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
		Name:             proto.String("quick_reply"),
		ButtonParamsJSON: proto.String(string(params)),
	})
	return mb
}

func (mb *MenuButton) AddListButton(buttonText string, sections []ListSection) *MenuButton {
	params, _ := json.Marshal(map[string]any{
		"title":    buttonText,
		"sections": sections,
	})
	mb.buttons = append(mb.buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
		Name:             proto.String("single_select"),
		ButtonParamsJSON: proto.String(string(params)),
	})
	return mb
}

func (mb *MenuButton) AddUrlButton(text, targetURL string) *MenuButton {
	params, _ := json.Marshal(map[string]string{
		"display_text": text,
		"url":          targetURL,
		"merchant_url": targetURL,
	})
	mb.buttons = append(mb.buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
		Name:             proto.String("cta_url"),
		ButtonParamsJSON: proto.String(string(params)),
	})
	return mb
}

func (mb *MenuButton) AddCopyButton(text, code string) *MenuButton {
	params, _ := json.Marshal(map[string]string{
		"display_text": text,
		"copy_code":    code,
	})
	mb.buttons = append(mb.buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
		Name:             proto.String("cta_copy"),
		ButtonParamsJSON: proto.String(string(params)),
	})
	return mb
}

func (mb *MenuButton) AddCallButton(text, phone string) *MenuButton {
	params, _ := json.Marshal(map[string]string{
		"display_text": text,
		"phone_number": phone,
	})
	mb.buttons = append(mb.buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
		Name:             proto.String("cta_call"),
		ButtonParamsJSON: proto.String(string(params)),
	})
	return mb
}

// Send builds and sends the WhatsApp Interactive NativeFlow card (TEST 5: ViewOnce + Location Thumbnail + mixed flow).
func (mb *MenuButton) Send() error {
	c := mb.ctx
	header := &waE2E.InteractiveMessage_Header{
		Title:    proto.String(mb.title),
		Subtitle: proto.String(mb.subtitle),
	}

	if len(mb.image) > 0 {
		up, err := c.Client.Upload(c.Ctx, mb.image, whatsmeow.MediaImage)
		if err != nil {
			log.Printf("⚠️ Gagal upload gambar banner: %v", err)
			header.HasMediaAttachment = proto.Bool(false)
		} else {
			mime := http.DetectContentType(mb.image)
			if !strings.HasPrefix(mime, "image/") {
				mime = "image/jpeg"
			}
			header.HasMediaAttachment = proto.Bool(true)
			header.Media = &waE2E.InteractiveMessage_Header_ImageMessage{
				ImageMessage: &waE2E.ImageMessage{
					Mimetype:      proto.String(mime),
					URL:           proto.String(up.URL),
					DirectPath:    proto.String(up.DirectPath),
					MediaKey:      up.MediaKey,
					FileEncSHA256: up.FileEncSHA256,
					FileSHA256:    up.FileSHA256,
					FileLength:    proto.Uint64(uint64(len(mb.image))),
					JPEGThumbnail: mb.image,
				},
			}
		}
	} else {
		thumb := mb.thumb
		if len(thumb) == 0 {
			thumb = GetDefaultBannerThumb()
		}
		if len(thumb) > 0 {
			header = &waE2E.InteractiveMessage_Header{
				HasMediaAttachment: proto.Bool(true),
				Media: &waE2E.InteractiveMessage_Header_LocationMessage{
					LocationMessage: &waE2E.LocationMessage{
						// PENTING: JANGAN isi DegreesLatitude / DegreesLongitude agar Android merender JPEGThumbnail
						Name:          proto.String(mb.title),
						Address:       proto.String(mb.subtitle),
						JPEGThumbnail: thumb,
					},
				},
			}
		} else {
			header.HasMediaAttachment = proto.Bool(false)
		}
	}

	// Pastikan jika hanya ada single_select, kita tambahkan quick_reply agar HyperMeow mengirim native_flow name="mixed"
	buttons := append([]*waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{}, mb.buttons...)
	if len(buttons) > 0 {
		allSingleSelect := true
		for _, b := range buttons {
			if b.GetName() != "single_select" {
				allSingleSelect = false
				break
			}
		}
		if allSingleSelect {
			qrParams, _ := json.Marshal(map[string]string{
				"display_text": "HOME",
				"id":           c.Cfg.GetPrefix() + "menu",
			})
			buttons = append(buttons, &waE2E.InteractiveMessage_NativeFlowMessage_NativeFlowButton{
				Name:             proto.String("quick_reply"),
				ButtonParamsJSON: proto.String(string(qrParams)),
			})
		}
	}

	interactive := &waE2E.InteractiveMessage{
		Header: header,
		Body: &waE2E.InteractiveMessage_Body{
			Text: proto.String(mb.body),
		},
		InteractiveMessage: &waE2E.InteractiveMessage_NativeFlowMessage_{
			NativeFlowMessage: &waE2E.InteractiveMessage_NativeFlowMessage{
				Buttons:           buttons,
				MessageParamsJSON: proto.String(""),
				MessageVersion:    proto.Int32(1),
			},
		},
	}

	if mb.footer != "" {
		interactive.Footer = &waE2E.InteractiveMessage_Footer{
			Text: proto.String(mb.footer),
		}
	}

	if c.Event != nil {
		interactive.ContextInfo = &waE2E.ContextInfo{
			StanzaID:      proto.String(c.Event.Info.ID),
			Participant:   proto.String(c.Event.Info.Sender.String()),
			QuotedMessage: c.Event.Message,
		}
	}

	msg := &waE2E.Message{
		ViewOnceMessage: &waE2E.FutureProofMessage{
			Message: &waE2E.Message{
				MessageContextInfo: &waE2E.MessageContextInfo{
					DeviceListMetadataVersion: proto.Int32(2),
				},
				InteractiveMessage: interactive,
			},
		},
	}

	targetChat := c.Chat
	if !c.IsGroup && targetChat.Server == types.HiddenUserServer && c.Event != nil && !c.Event.Info.SenderAlt.IsEmpty() && c.Event.Info.SenderAlt.Server == types.DefaultUserServer {
		targetChat = c.Event.Info.SenderAlt
	}

	resp, err := c.Client.SendMessage(c.Ctx, targetChat, msg)
	if err != nil {
		log.Printf("⚠️ Gagal kirim interactive message ke %s: %v (fallback ke teks)", targetChat.String(), err)
		fallback := mb.body
		if mb.footer != "" {
			fallback += "\n\n" + mb.footer
		}
		_, ferr := c.Reply(fallback)
		return ferr
	}
	log.Printf("📤 Interactive terkirim ke %s (id=%s)", targetChat.String(), resp.ID)
	return nil
}
