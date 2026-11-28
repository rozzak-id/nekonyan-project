package database

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type User struct {
	JID          string         `json:"jid"`
	Name         string         `json:"name"`
	Registered   bool           `json:"registered"`
	RegAge       int            `json:"reg_age"`
	RegTime      int64          `json:"reg_time"`
	Banned       bool           `json:"banned"`
	BanReason    string         `json:"ban_reason,omitempty"`
	Premium      bool           `json:"premium"`
	PremiumUntil int64          `json:"premium_until,omitempty"`
	Energi       int            `json:"energi"`
	Koin         int64          `json:"koin"`
	Bank         int64          `json:"bank"`
	Exp          int64          `json:"exp"`
	Level        int            `json:"level"`
	HP           int            `json:"hp"`
	MaxHP        int            `json:"max_hp"`
	Attack       int            `json:"attack"`
	Defense      int            `json:"defense"`
	Stamina      int            `json:"stamina"`
	Sword        int            `json:"sword"`
	Armor        int            `json:"armor"`
	Pickaxe      int            `json:"pickaxe"`
	FishingRod   int            `json:"fishing_rod"`
	ClanID       string         `json:"clan_id,omitempty"`
	Partner      string         `json:"partner,omitempty"`
	AFK          bool           `json:"afk"`
	AFKReason    string         `json:"afk_reason,omitempty"`
	AFKTime      int64          `json:"afk_time,omitempty"`
	Inventory    map[string]int `json:"inventory"`
	Cooldowns    map[string]int64 `json:"cooldowns"`
	Notes        map[string]string `json:"notes,omitempty"`
	HitCount     int64          `json:"hit_count"`
}

type Group struct {
	JID           string              `json:"jid"`
	Name          string              `json:"name"`
	Banned        bool                `json:"banned"`
	Welcome       bool                `json:"welcome"`
	Goodbye       bool                `json:"goodbye"`
	WelcomeText   string              `json:"welcome_text,omitempty"`
	GoodbyeText   string              `json:"goodbye_text,omitempty"`
	AntiLink      bool                `json:"antilink"`
	AntiLinkKick  bool                `json:"antilink_kick"`
	AntiLinkGC    bool                `json:"antilink_gc"`
	AntiToxic     bool                `json:"antitoxic"`
	AntiSpam      bool                `json:"antispam"`
	AntiSticker   bool                `json:"antisticker"`
	AntiMedia     bool                `json:"antimedia"`
	AntiDocument  bool                `json:"antidocument"`
	AntiVirtex    bool                `json:"antivirtex"`
	AntiBot       bool                `json:"antibot"`
	AntiDelete    bool                `json:"antidelete"`
	AntiViewOnce  bool                `json:"antiviewonce"`
	AutoSticker   bool                `json:"autosticker"`
	AutoAI        bool                `json:"autoai"`
	AutoDownload  bool                `json:"autodl"`
	Muted         bool                `json:"muted"`
	MutedMembers  map[string]bool     `json:"muted_members,omitempty"`
	Warns         map[string]int      `json:"warns,omitempty"`
	MaxWarn       int                 `json:"max_warn"`
	ToxicWords    []string            `json:"toxic_words,omitempty"`
	AutoReplies   map[string]string   `json:"auto_replies,omitempty"`
	AbsenActive   bool                `json:"absen_active,omitempty"`
	AbsenTitle    string              `json:"absen_title,omitempty"`
	AbsenList     []string            `json:"absen_list,omitempty"`
}

type Clan struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Leader   string   `json:"leader"`
	Members  []string `json:"members"`
	Level    int      `json:"level"`
	Exp      int64    `json:"exp"`
	Wins     int      `json:"wins"`
	Losses   int      `json:"losses"`
	Created  int64    `json:"created"`
}

type Stats struct {
	TotalCommands int64            `json:"total_commands"`
	CommandHits   map[string]int64 `json:"command_hits"`
	StartTime     int64            `json:"start_time"`
}

type StoreData struct {
	Users   map[string]*User  `json:"users"`
	Groups  map[string]*Group `json:"groups"`
	Clans   map[string]*Clan  `json:"clans"`
	Owners  []string          `json:"owners"`
	Stats   Stats             `json:"stats"`
	Updated int64             `json:"updated"`
}

type DB struct {
	mu           sync.RWMutex
	path         string
	defaultEnergi int
	data         StoreData
	dirty        bool
}

func New(path string, defaultEnergi int) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	db := &DB{
		path:          path,
		defaultEnergi: defaultEnergi,
		data: StoreData{
			Users:  make(map[string]*User),
			Groups: make(map[string]*Group),
			Clans:  make(map[string]*Clan),
			Owners: []string{},
			Stats: Stats{
				CommandHits: make(map[string]int64),
				StartTime:   time.Now().Unix(),
			},
		},
	}
	if raw, err := os.ReadFile(path); err == nil && len(raw) > 0 {
		_ = json.Unmarshal(raw, &db.data)
		if db.data.Users == nil {
			db.data.Users = make(map[string]*User)
		}
		if db.data.Groups == nil {
			db.data.Groups = make(map[string]*Group)
		}
		if db.data.Clans == nil {
			db.data.Clans = make(map[string]*Clan)
		}
		if db.data.Stats.CommandHits == nil {
			db.data.Stats.CommandHits = make(map[string]int64)
		}
	}
	go db.autoSaveLoop()
	return db, nil
}

func (d *DB) autoSaveLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		d.mu.Lock()
		dirty := d.dirty
		d.mu.Unlock()
		if dirty {
			_ = d.Save()
		}
	}
}

func (d *DB) Save() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.data.Updated = time.Now().Unix()
	raw, err := json.MarshalIndent(&d.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := d.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp, d.path); err != nil {
		_ = os.WriteFile(d.path, raw, 0644)
		_ = os.Remove(tmp)
	}
	d.dirty = false
	return nil
}

func (d *DB) MarkDirty() {
	d.mu.Lock()
	d.dirty = true
	d.mu.Unlock()
}

func (d *DB) GetUser(jid, pushName string) *User {
	d.mu.Lock()
	defer d.mu.Unlock()
	u, ok := d.data.Users[jid]
	if !ok {
		u = &User{
			JID:        jid,
			Name:       pushName,
			Energi:     d.defaultEnergi,
			Koin:       5000,
			Level:      1,
			HP:         100,
			MaxHP:      100,
			Attack:     15,
			Defense:    10,
			Stamina:    100,
			Sword:      1,
			Armor:      1,
			Pickaxe:    1,
			FishingRod: 1,
			Inventory:  make(map[string]int),
			Cooldowns:  make(map[string]int64),
			Notes:      make(map[string]string),
		}
		d.data.Users[jid] = u
		d.dirty = true
	}
	if u.Name == "" && pushName != "" {
		u.Name = pushName
	}
	if u.Inventory == nil {
		u.Inventory = make(map[string]int)
	}
	if u.Cooldowns == nil {
		u.Cooldowns = make(map[string]int64)
	}
	if u.Notes == nil {
		u.Notes = make(map[string]string)
	}
	if u.MaxHP == 0 {
		u.MaxHP = 100
		u.HP = 100
		u.Attack = 15
		u.Defense = 10
		u.Stamina = 100
	}
	if u.Premium && u.PremiumUntil > 0 && time.Now().Unix() > u.PremiumUntil {
		u.Premium = false
		u.PremiumUntil = 0
		d.dirty = true
	}
	return u
}

func (d *DB) UpdateUser(jid string, fn func(u *User)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	u, ok := d.data.Users[jid]
	if !ok {
		u = &User{
			JID:        jid,
			Energi:     d.defaultEnergi,
			Koin:       5000,
			Level:      1,
			HP:         100,
			MaxHP:      100,
			Attack:     15,
			Defense:    10,
			Stamina:    100,
			Sword:      1,
			Armor:      1,
			Pickaxe:    1,
			FishingRod: 1,
			Inventory:  make(map[string]int),
			Cooldowns:  make(map[string]int64),
			Notes:      make(map[string]string),
		}
		d.data.Users[jid] = u
	}
	if u.Inventory == nil {
		u.Inventory = make(map[string]int)
	}
	if u.Cooldowns == nil {
		u.Cooldowns = make(map[string]int64)
	}
	if u.Notes == nil {
		u.Notes = make(map[string]string)
	}
	fn(u)
	// Level up check
	for u.Exp >= int64(u.Level*1000) {
		u.Exp -= int64(u.Level * 1000)
		u.Level++
		u.MaxHP += 20
		u.HP = u.MaxHP
		u.Attack += 5
		u.Defense += 3
	}
	d.dirty = true
}

func (d *DB) GetGroup(jid string) *Group {
	d.mu.Lock()
	defer d.mu.Unlock()
	g, ok := d.data.Groups[jid]
	if !ok {
		g = &Group{
			JID:          jid,
			MaxWarn:      3,
			Warns:        make(map[string]int),
			MutedMembers: make(map[string]bool),
			AutoReplies:  make(map[string]string),
		}
		d.data.Groups[jid] = g
		d.dirty = true
	}
	if g.Warns == nil {
		g.Warns = make(map[string]int)
	}
	if g.MutedMembers == nil {
		g.MutedMembers = make(map[string]bool)
	}
	if g.AutoReplies == nil {
		g.AutoReplies = make(map[string]string)
	}
	if g.MaxWarn == 0 {
		g.MaxWarn = 3
	}
	return g
}

func (d *DB) UpdateGroup(jid string, fn func(g *Group)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	g, ok := d.data.Groups[jid]
	if !ok {
		g = &Group{
			JID:          jid,
			MaxWarn:      3,
			Warns:        make(map[string]int),
			MutedMembers: make(map[string]bool),
			AutoReplies:  make(map[string]string),
		}
		d.data.Groups[jid] = g
	}
	if g.Warns == nil {
		g.Warns = make(map[string]int)
	}
	if g.MutedMembers == nil {
		g.MutedMembers = make(map[string]bool)
	}
	if g.AutoReplies == nil {
		g.AutoReplies = make(map[string]string)
	}
	fn(g)
	d.dirty = true
}

func (d *DB) RecordCommand(cmd string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.data.Stats.TotalCommands++
	d.data.Stats.CommandHits[cmd]++
	d.dirty = true
}

func (d *DB) GetStats() (totalUsers, totalGroups, totalClans int, totalCmds int64) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.data.Users), len(d.data.Groups), len(d.data.Clans), d.data.Stats.TotalCommands
}

func (d *DB) AllUsers() []*User {
	d.mu.RLock()
	defer d.mu.RUnlock()
	list := make([]*User, 0, len(d.data.Users))
	for _, u := range d.data.Users {
		cp := *u
		list = append(list, &cp)
	}
	return list
}

func (d *DB) AllGroups() []*Group {
	d.mu.RLock()
	defer d.mu.RUnlock()
	list := make([]*Group, 0, len(d.data.Groups))
	for _, g := range d.data.Groups {
		cp := *g
		list = append(list, &cp)
	}
	return list
}

func (d *DB) TopUsersByKoin(limit int) []*User {
	list := d.AllUsers()
	sort.Slice(list, func(i, j int) bool { return (list[i].Koin + list[i].Bank) > (list[j].Koin + list[j].Bank) })
	if len(list) > limit {
		list = list[:limit]
	}
	return list
}

func (d *DB) TopUsersByLevel(limit int) []*User {
	list := d.AllUsers()
	sort.Slice(list, func(i, j int) bool {
		if list[i].Level == list[j].Level {
			return list[i].Exp > list[j].Exp
		}
		return list[i].Level > list[j].Level
	})
	if len(list) > limit {
		list = list[:limit]
	}
	return list
}

func (d *DB) ResetAllEnergi(defaultVal, premVal int) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	count := 0
	for _, u := range d.data.Users {
		if u.Premium {
			u.Energi = premVal
		} else {
			u.Energi = defaultVal
		}
		count++
	}
	d.dirty = true
	return count
}

func (d *DB) AddExtraOwner(num string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, o := range d.data.Owners {
		if o == num {
			return
		}
	}
	d.data.Owners = append(d.data.Owners, num)
	d.dirty = true
}

func (d *DB) DelExtraOwner(num string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i, o := range d.data.Owners {
		if o == num {
			d.data.Owners = append(d.data.Owners[:i], d.data.Owners[i+1:]...)
			d.dirty = true
			return true
		}
	}
	return false
}

func (d *DB) IsExtraOwner(num string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, o := range d.data.Owners {
		if o == num {
			return true
		}
	}
	return false
}

func (d *DB) GetExtraOwners() []string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	out := make([]string, len(d.data.Owners))
	copy(out, d.data.Owners)
	return out
}

// Clan helpers
func (d *DB) GetClan(id string) *Clan {
	d.mu.RLock()
	defer d.mu.RUnlock()
	c, ok := d.data.Clans[id]
	if !ok {
		return nil
	}
	cp := *c
	return &cp
}

func (d *DB) SaveClan(c *Clan) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.data.Clans[c.ID] = c
	d.dirty = true
}

func (d *DB) DeleteClan(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.data.Clans, id)
	d.dirty = true
}

func (d *DB) AllClans() []*Clan {
	d.mu.RLock()
	defer d.mu.RUnlock()
	list := make([]*Clan, 0, len(d.data.Clans))
	for _, c := range d.data.Clans {
		cp := *c
		list = append(list, &cp)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Wins == list[j].Wins {
			return list[i].Exp > list[j].Exp
		}
		return list[i].Wins > list[j].Wins
	})
	return list
}
