package bot

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/mdp/qrterminal/v3"
	whatsmeow "github.com/polymorfa/hypermeow"
	"github.com/polymorfa/hypermeow/proto/waE2E"
	"github.com/polymorfa/hypermeow/store/sqlstore"
	"github.com/polymorfa/hypermeow/types"
	"github.com/polymorfa/hypermeow/types/events"
	waLog "github.com/polymorfa/hypermeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"

	"nekonyan-project/internal/config"
	"nekonyan-project/internal/database"
)

type Engine struct {
	Client         *whatsmeow.Client
	Cfg            *config.Config
	DB             *database.DB
	Router         *Router
	StartTime      time.Time
	offlineSyncing atomic.Bool
}

func NewEngine(cfg *config.Config, db *database.DB, router *Router) (*Engine, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.Session.DBPath), 0755); err != nil {
		return nil, err
	}

	ctx := context.Background()
	dbLog := waLog.Stdout("Database", "WARN", true)
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)", cfg.Session.DBPath)
	container, err := sqlstore.New(ctx, "sqlite", dsn, dbLog)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka SQLite session store: %w", err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil device store: %w", err)
	}

	clientLog := waLog.Stdout("HyperMeow", "WARN", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	eng := &Engine{
		Client:    client,
		Cfg:       cfg,
		DB:        db,
		Router:    router,
		StartTime: time.Now(),
	}

	client.AddEventHandler(eng.eventHandler)
	go eng.dailyResetLoop()
	return eng, nil
}

func (e *Engine) Start(ctx context.Context) error {
	if e.Client.Store.ID == nil {
		// Not logged in yet
		if e.Cfg.Session.UsePairingCode {
			phone := config.NormalizePhone(e.Cfg.Session.PairingNumber)
			if phone == "" || phone == "628xxxxxxxxxx" {
				return fmt.Errorf("isi session.pairing_number di config.json dengan nomor WhatsApp aktif (contoh: 628123456789)")
			}
			qrChan, _ := e.Client.GetQRChannel(ctx)
			if err := e.Client.Connect(); err != nil {
				return err
			}
			go func() {
				paired := false
				for evt := range qrChan {
					if evt.Event == "code" && !paired {
						paired = true
						code, err := e.Client.PairPhone(ctx, phone, true, whatsmeow.PairClientChrome, "Chrome (Linux)")
						if err != nil {
							log.Printf("❌ Gagal generate Pairing Code: %v", err)
							continue
						}
						fmt.Println("\n==========================================")
						fmt.Printf("🔑 PAIRING CODE (%s): %s\n", phone, code)
						fmt.Println("Masukkan kode di WhatsApp -> Perangkat Tertaut -> Tautkan dengan nomor telepon")
						fmt.Println("==========================================")
					} else if evt.Event == "success" {
						log.Println("✅ Berhasil login dengan Pairing Code!")
					}
				}
			}()
		} else {
			qrChan, _ := e.Client.GetQRChannel(ctx)
			if err := e.Client.Connect(); err != nil {
				return err
			}
			go func() {
				for evt := range qrChan {
					if evt.Event == "code" {
						fmt.Println("\n📱 Scan QR Code di bawah ini dengan WhatsApp:")
						qrterminal.GenerateHalfBlock(evt.Code, qrterminal.L, os.Stdout)
					} else if evt.Event == "success" {
						log.Println("✅ Berhasil login dengan QR Code!")
					} else {
						log.Printf("ℹ️ QR event: %s", evt.Event)
					}
				}
			}()
		}
	} else {
		if err := e.Client.Connect(); err != nil {
			return err
		}
		log.Printf("✅ %s tersambung kembali sebagai %s", e.Cfg.Bot.Name, e.Client.Store.ID.User)
	}
	return nil
}

func (e *Engine) Stop() {
	_ = e.DB.Save()
	e.Client.Disconnect()
}

func (e *Engine) SendSimpleText(to types.JID, text string, mentions []string) (*whatsmeow.SendResponse, error) {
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
	resp, err := e.Client.SendMessage(context.Background(), to, msg)
	return &resp, err
}

func (e *Engine) eventHandler(rawEvt any) {
	switch evt := rawEvt.(type) {
	case *events.OfflineSyncPreview:
		if evt.Messages > 0 {
			e.offlineSyncing.Store(true)
			log.Printf("⏳ Sinkronisasi pesan offline dimulai (%d pesan dilewati agar tidak spam)...", evt.Messages)
			go func() {
				time.Sleep(15 * time.Second)
				if e.offlineSyncing.CompareAndSwap(true, false) {
					log.Println("✅ Timeout sinkronisasi offline (15s), bot aktif menerima pesan baru.")
				}
			}()
		}

	case *events.OfflineSyncCompleted:
		e.offlineSyncing.Store(false)
		log.Printf("✅ Sinkronisasi pesan offline selesai (%d item dilewati). Bot siap menerima pesan baru.", evt.Count)

	case *events.Connected:
		e.offlineSyncing.Store(false)
		e.StartTime = time.Now()
		log.Printf("🐱 %s ONLINE! (Prefix: %s | Mode: %s | Commands: %d)", e.Cfg.Bot.Name, e.Cfg.GetPrefix(), e.Cfg.GetMode(), e.Router.TotalCommands())

	case *events.Message:
		if evt.Info.Chat.Server == types.BroadcastServer || evt.Info.Chat.Server == types.NewsletterServer {
			return
		}
		// Abaikan pesan backlog saat offline sync
		if e.offlineSyncing.Load() {
			return
		}
		msgTime := evt.Info.Timestamp
		if !msgTime.IsZero() {
			age := time.Since(msgTime)
			// Skip pesan lama (sebelum bot konek), tapi tetap aman kalau jam PC meleset ekstrem (> 12 jam)
			if msgTime.Before(e.StartTime.Add(-15*time.Second)) && age > 15*time.Second && age < 12*time.Hour {
				return
			}
		}
		body := ExtractText(evt.Message)
		if e.Cfg.Features.AutoRead && !evt.Info.IsFromMe {
			go func() {
				_ = e.Client.MarkRead(context.Background(), []types.MessageID{evt.Info.ID}, time.Now(), evt.Info.Chat, evt.Info.Sender)
			}()
		}
		if e.Cfg.Features.LogMessage && body != "" {
			chatType := "DM"
			if evt.Info.IsGroup {
				chatType = "GC"
			}
			log.Printf("[%s] %s (%s): %s", chatType, evt.Info.PushName, evt.Info.Sender.User, body)
		}
		c := &Context{
			Engine:    e,
			Client:    e.Client,
			Event:     evt,
			Cfg:       e.Cfg,
			DB:        e.DB,
			Chat:      evt.Info.Chat,
			Sender:    evt.Info.Sender,
			SenderStr: evt.Info.Sender.String(),
			PushName:  evt.Info.PushName,
			IsGroup:   evt.Info.IsGroup,
			IsFromMe:  evt.Info.IsFromMe,
			Body:      body,
			Quoted:    ExtractContextInfo(evt.Message),
			Ctx:       context.Background(),
		}
		go e.Router.Dispatch(c)

	case *events.GroupInfo:
		if e.offlineSyncing.Load() {
			return
		}
		go e.handleGroupInfoEvent(evt)

	case *events.CallOffer:
		if e.offlineSyncing.Load() {
			return
		}
		if e.Cfg.Features.AntiCall {
			go func() {
				_ = e.Client.RejectCall(context.Background(), evt.CallCreator, evt.CallID)
				_, _ = e.SendSimpleText(evt.CallCreator, e.Cfg.Messages.RejectCall, nil)
				if e.Cfg.Features.BlockIfCall {
					_, _ = e.Client.UpdateBlocklist(context.Background(), evt.CallCreator, events.BlocklistChangeActionBlock, "")
				}
			}()
		}
	}
}

func (e *Engine) dailyResetLoop() {
	for {
		now := time.Now()
		next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		time.Sleep(time.Until(next))
		if e.Cfg.Features.DailyLimitReset {
			n := e.DB.ResetAllEnergi(e.Cfg.Energi.Default, e.Cfg.Energi.Premium)
			log.Printf("🔄 Daily reset energi selesai untuk %d user.", n)
		}
	}
}
