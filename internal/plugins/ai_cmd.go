package plugins

import (
	"fmt"
	"net/url"
	"strings"

	"nekonyan-project/internal/bot"
	"nekonyan-project/internal/util"
)

func askPublicAI(prompt, systemPrompt string) (string, error) {
	// Primary: Pollinations OpenAI-compatible text endpoint (free, no key needed)
	payload := map[string]any{
		"model": "openai",
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": prompt},
		},
	}
	var res struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := util.HTTPPostJSON("https://text.pollinations.ai/openai", payload, &res, nil); err == nil && len(res.Choices) > 0 && res.Choices[0].Message.Content != "" {
		return strings.TrimSpace(res.Choices[0].Message.Content), nil
	}
	// Fallback: OURIN's nexray endpoint
	var nx struct {
		Status bool   `json:"status"`
		Result string `json:"result"`
	}
	if err := util.HTTPGetJSON("https://api.nexray.eu.cc/ai/gpt-3.5-turbo?text="+url.QueryEscape(prompt), &nx, nil); err == nil && nx.Status && nx.Result != "" {
		return strings.TrimSpace(nx.Result), nil
	}
	return "", fmt.Errorf("layanan AI sedang sibuk, coba beberapa saat lagi")
}

func askGeminiOfficial(apiKey, prompt string) (string, error) {
	u := "https://generativelanguage.googleapis.com/v1beta/models/gemini-2.0-flash:generateContent?key=" + url.QueryEscape(apiKey)
	payload := map[string]any{
		"contents": []map[string]any{
			{"parts": []map[string]string{{"text": prompt}}},
		},
	}
	var res struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := util.HTTPPostJSON(u, payload, &res, nil); err != nil {
		return "", err
	}
	if len(res.Candidates) > 0 && len(res.Candidates[0].Content.Parts) > 0 {
		return res.Candidates[0].Content.Parts[0].Text, nil
	}
	return "", fmt.Errorf("respons Gemini kosong")
}

func registerAI(r *bot.Router) {
	regChatAI := func(name string, aliases []string, desc, sysPrompt string) {
		r.Register(bot.Command{
			Name: name, Aliases: aliases, Category: "ai", Cooldown: 5, Energi: 1, Description: desc,
			Handler: func(c *bot.Context) error {
				if c.Text == "" {
					_, err := c.Reply(fmt.Sprintf("🤖 *%s*\nContoh: `.%s Jelaskan tentang bahasa Go`", strings.ToUpper(name), name))
					return err
				}
				c.React("⏳")
				var ans string
				var err error
				if name == "gemini" && c.Cfg.APIKeys.Gemini != "" {
					ans, err = askGeminiOfficial(c.Cfg.APIKeys.Gemini, c.Text)
				} else {
					ans, err = askPublicAI(c.Text, sysPrompt)
				}
				if err != nil {
					return err
				}
				c.React("✅")
				_, err = c.Reply(util.Truncate(ans, 4000))
				return err
			},
		})
	}

	regChatAI("ai", []string{"nekonyan", "nekonyanai", "ourinai"}, "Chat dengan Nekonyan AI",
		"Kamu adalah Nekonyan Project, asisten AI WhatsApp yang ramah, cerdas, dan berbahasa Indonesia.")
	regChatAI("gpt4o", []string{"gpt", "gpt4", "chatgpt"}, "Chat dengan GPT-4o AI",
		"You are a helpful, concise AI assistant. Respond in the same language as the user.")
	regChatAI("gemini", nil, "Chat dengan Google Gemini AI",
		"Kamu adalah Gemini AI yang cerdas dan informatif. Jawab dalam bahasa pengguna.")
	regChatAI("qwen", []string{"qwen3"}, "Chat dengan Qwen AI",
		"Kamu adalah Qwen AI, asisten pemrograman dan pengetahuan umum yang akurat.")
	regChatAI("muslimai", nil, "Tanya jawab seputar Islam dengan AI",
		"Kamu adalah asisten edukasi Islam yang sopan, merujuk Al-Quran dan Hadits shahih, berbahasa Indonesia.")
	regChatAI("matematika", []string{"mathai"}, "Selesaikan soal matematika langkah demi langkah",
		"Kamu adalah guru matematika. Selesaikan soal matematika dengan langkah-langkah jelas dan rapi.")
	regChatAI("quillbot", []string{"parafrase"}, "Parafrase teks agar lebih rapi",
		"Parafrase kalimat berikut agar lebih profesional, natural, dan rapi dalam bahasa yang sama.")
	regChatAI("simi", nil, "Ngobrol santai bareng Simi",
		"Kamu adalah Simi, teman ngobrol yang kocak, santai, gaul, dan suka bercanda dalam bahasa Indonesia.")

	r.Register(bot.Command{
		Name: "txt2img", Aliases: []string{"imagine", "text2img", "aiimg"}, Category: "ai", Cooldown: 8, Energi: 2,
		Description: "Generate gambar dari teks prompt AI (.txt2img cute anime cat)",
		Handler: func(c *bot.Context) error {
			if c.Text == "" {
				_, err := c.Reply("❌ Masukkan prompt gambar. Contoh: `.txt2img cute cyberpunk cat anime style`")
				return err
			}
			c.React("⏳")
			u := "https://image.pollinations.ai/prompt/" + url.PathEscape(c.Text) + "?width=1024&height=1024&nologo=true"
			img, status, err := util.HTTPGet(u, nil)
			if err != nil || status != 200 || len(img) < 1000 {
				return fmt.Errorf("gagal generate gambar AI")
			}
			c.React("✅")
			return c.SendImage(img, "🎨 *AI Image Generator*\nPrompt: _"+c.Text+"_")
		},
	})
}
