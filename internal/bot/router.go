package bot

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/polymorfa/hypermeow/types"
	"nekonyan-project/internal/database"
	"nekonyan-project/internal/util"
)

type HandlerFunc func(c *Context) error
type PassiveFunc func(c *Context) bool // returns true if message was handled/consumed

type Command struct {
	Name        string
	Aliases     []string
	Category    string
	Description string
	Usage       string
	Example     string
	IsOwner     bool
	IsPremium   bool
	IsGroup     bool
	IsPrivate   bool
	IsAdmin     bool
	IsBotAdmin  bool
	Cooldown    int // seconds
	Energi      int // energy/limit cost
	Handler     HandlerFunc
}

type Router struct {
	mu        sync.RWMutex
	commands  map[string]*Command // name/alias -> Command
	unique    []*Command          // deduplicated list
	byCat     map[string][]*Command
	passives  []PassiveFunc
	cooldowns map[string]time.Time // sender:cmd -> expire
}

func NewRouter() *Router {
	return &Router{
		commands:  make(map[string]*Command),
		byCat:     make(map[string][]*Command),
		cooldowns: make(map[string]time.Time),
	}
}

func (r *Router) Register(cmd Command) {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := cmd
	cp.Name = strings.ToLower(cp.Name)
	cp.Category = strings.ToLower(cp.Category)
	r.unique = append(r.unique, &cp)
	r.commands[cp.Name] = &cp
	for _, a := range cp.Aliases {
		r.commands[strings.ToLower(a)] = &cp
	}
	r.byCat[cp.Category] = append(r.byCat[cp.Category], &cp)
}

func (r *Router) RegisterPassive(fn PassiveFunc) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.passives = append(r.passives, fn)
}

func (r *Router) Get(name string) (*Command, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, ok := r.commands[strings.ToLower(name)]
	return c, ok
}

func (r *Router) AllCommands() []*Command {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]*Command, len(r.unique))
	copy(out, r.unique)
	return out
}

func (r *Router) Categories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cats := make([]string, 0, len(r.byCat))
	for k := range r.byCat {
		cats = append(cats, k)
	}
	sort.Strings(cats)
	return cats
}

func (r *Router) CommandsByCategory(cat string) []*Command {
	r.mu.RLock()
	defer r.mu.RUnlock()
	list := r.byCat[strings.ToLower(cat)]
	out := make([]*Command, len(list))
	copy(out, list)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (r *Router) TotalCommands() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.unique)
}

func (r *Router) Dispatch(c *Context) {
	// Self mode check
	if c.Cfg.GetMode() == "self" && !c.IsOwner() {
		return
	}

	// Ensure user exists in DB
	u := c.DB.GetUser(c.SenderStr, c.PushName)

	// Run passive handlers first (AFK, Group Protection, Games, AutoReply)
	r.mu.RLock()
	passives := make([]PassiveFunc, len(r.passives))
	copy(passives, r.passives)
	r.mu.RUnlock()
	for _, fn := range passives {
		if fn(c) {
			return
		}
	}

	// Parse prefix
	prefix := c.Cfg.GetPrefix()
	body := strings.TrimSpace(c.Body)
	if body == "" || !strings.HasPrefix(body, prefix) {
		return
	}
	withoutPrefix := strings.TrimSpace(strings.TrimPrefix(body, prefix))
	if withoutPrefix == "" {
		return
	}
	fields := strings.Fields(withoutPrefix)
	cmdName := strings.ToLower(fields[0])
	c.Prefix = prefix
	c.Command = cmdName
	if len(fields) > 1 {
		c.Args = fields[1:]
		c.Text = strings.TrimSpace(withoutPrefix[len(fields[0]):])
	}

	cmd, ok := r.Get(cmdName)
	if !ok {
		// Suggest closest command if very close (distance <= 2)
		if suggestion := r.findClosest(cmdName); suggestion != "" {
			_, _ = c.Reply(fmt.Sprintf("❓ Command *%s%s* tidak ditemukan.\nMungkin maksud kamu: *%s%s*?", prefix, cmdName, prefix, suggestion))
		}
		return
	}

	// Banned user check
	if u.Banned && !c.IsOwner() {
		_, _ = c.Reply(c.Cfg.Messages.Banned)
		return
	}

	// Banned group check
	if c.IsGroup && !c.IsOwner() {
		g := c.DB.GetGroup(c.Chat.String())
		if g.Banned && cmd.Name != "unbanchat" {
			return
		}
		if g.MutedMembers[c.SenderStr] {
			return
		}
	}

	// Permission checks
	if cmd.IsOwner && !c.IsOwner() {
		_, _ = c.Reply(c.Cfg.Messages.OwnerOnly)
		return
	}
	if cmd.IsPremium && !c.IsPremium() {
		_, _ = c.Reply(c.Cfg.Messages.PremiumOnly)
		return
	}
	if cmd.IsGroup && !c.IsGroup {
		_, _ = c.Reply(c.Cfg.Messages.GroupOnly)
		return
	}
	if cmd.IsPrivate && c.IsGroup {
		_, _ = c.Reply(c.Cfg.Messages.PrivateOnly)
		return
	}
	if cmd.IsAdmin && !c.IsAdmin() {
		_, _ = c.Reply(c.Cfg.Messages.AdminOnly)
		return
	}
	if cmd.IsBotAdmin && !c.IsBotAdmin() {
		_, _ = c.Reply(c.Cfg.Messages.BotAdminOnly)
		return
	}

	// Registration check
	if c.Cfg.Registration.Enabled && !u.Registered && !c.IsOwner() && cmd.Name != "daftar" && cmd.Name != "menu" && cmd.Name != "help" {
		_, _ = c.Reply(fmt.Sprintf("📝 Kamu belum terdaftar! Ketik *%sdaftar nama.umur* terlebih dahulu.", prefix))
		return
	}

	// Cooldown check
	if cmd.Cooldown > 0 && !c.IsOwner() {
		key := c.SenderStr + ":" + cmd.Name
		r.mu.Lock()
		exp, exists := r.cooldowns[key]
		now := time.Now()
		if exists && now.Before(exp) {
			rem := int(time.Until(exp).Seconds()) + 1
			r.mu.Unlock()
			_, _ = c.Reply(fmt.Sprintf(c.Cfg.Messages.Cooldown, rem))
			return
		}
		r.cooldowns[key] = now.Add(time.Duration(cmd.Cooldown) * time.Second)
		r.mu.Unlock()
	}

	// Energi / limit check
	if c.Cfg.Energi.Enabled && cmd.Energi > 0 && !c.IsOwner() && !c.IsPremium() {
		if u.Energi < cmd.Energi {
			_, _ = c.Reply(c.Cfg.Messages.EnergiExceeded)
			return
		}
		c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
			usr.Energi -= cmd.Energi
		})
	}

	// Auto typing & auto read
	if c.Cfg.Features.AutoRead && c.Event != nil {
		_ = c.Client.MarkRead(c.Ctx, []types.MessageID{c.Event.Info.ID}, time.Now(), c.Chat, c.Sender)
	}
	if c.Cfg.Features.AutoTyping {
		_ = c.Client.SendChatPresence(c.Ctx, c.Chat, types.ChatPresenceComposing, types.ChatPresenceMediaText)
		defer func() {
			_ = c.Client.SendChatPresence(c.Ctx, c.Chat, types.ChatPresencePaused, types.ChatPresenceMediaText)
		}()
	}

	// Record stats + user exp
	c.DB.RecordCommand(cmd.Name)
	c.DB.UpdateUser(c.SenderStr, func(usr *database.User) {
		usr.HitCount++
		usr.Exp += 10
	})

	// Execute command safely
	log.Printf("⚡ Exec %s%s | chat=%s | sender=%s", prefix, cmd.Name, c.Chat.String(), c.SenderStr)
	if err := cmd.Handler(c); err != nil {
		log.Printf("❌ Error command %s%s: %v", prefix, cmd.Name, err)
		c.React("❌")
		_, _ = c.Reply(fmt.Sprintf("Error pada %s%s:\n%v", prefix, cmd.Name, err))
	}
}

func (r *Router) findClosest(input string) string {
	if len(input) < 3 {
		return ""
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	best := ""
	bestDist := 3
	for _, cmd := range r.unique {
		d := util.Levenshtein(input, cmd.Name)
		if d < bestDist {
			bestDist = d
			best = cmd.Name
		}
	}
	return best
}
