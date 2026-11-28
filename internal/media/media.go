package media

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runFFmpeg(args ...string) ([]byte, error) {
	cmd := exec.Command("ffmpeg", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg error: %v (%s)", err, stderr.String())
	}
	return out, nil
}

// ImageToSticker converts an image (jpg/png/webp) to 512x512 WebP sticker with WhatsApp EXIF metadata.
func ImageToSticker(data []byte, packname, author string) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "nekonyan-stk-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.img")
	outPath := filepath.Join(tmpDir, "out.webp")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}

	_, err = runFFmpeg(
		"-y", "-i", inPath,
		"-vf", "scale=512:512:force_original_aspect_ratio=decrease,format=rgba,pad=512:512:(ow-iw)/2:(oh-ih)/2:color=#00000000",
		"-vcodec", "libwebp",
		"-lossless", "0",
		"-q:v", "75",
		"-preset", "default",
		"-an", "-vsync", "0",
		outPath,
	)
	if err != nil {
		return nil, err
	}
	webpData, err := os.ReadFile(outPath)
	if err != nil {
		return nil, err
	}
	return InjectWebPExif(webpData, packname, author), nil
}

// VideoToSticker converts a short video/gif to animated WebP sticker.
func VideoToSticker(data []byte, packname, author string) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "nekonyan-vstk-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.mp4")
	outPath := filepath.Join(tmpDir, "out.webp")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}

	_, err = runFFmpeg(
		"-y", "-i", inPath,
		"-t", "7",
		"-vf", "fps=15,scale=512:512:force_original_aspect_ratio=decrease,format=rgba,pad=512:512:(ow-iw)/2:(oh-ih)/2:color=#00000000",
		"-vcodec", "libwebp",
		"-lossless", "0",
		"-q:v", "50",
		"-loop", "0",
		"-preset", "default",
		"-an", "-vsync", "0",
		outPath,
	)
	if err != nil {
		return nil, err
	}
	webpData, err := os.ReadFile(outPath)
	if err != nil {
		return nil, err
	}
	return InjectWebPExif(webpData, packname, author), nil
}

// WebPToPNG converts a WebP sticker back to PNG image.
func WebPToPNG(data []byte) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "nekonyan-png-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.webp")
	outPath := filepath.Join(tmpDir, "out.png")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}
	_, err = runFFmpeg("-y", "-i", inPath, outPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(outPath)
}

// AudioEffect applies an FFmpeg audio filter (bass, nightcore, slow, fast, robot, reverse, earrape, blown, deep, fat, smooth, squirrel).
func AudioEffect(data []byte, effect string) ([]byte, error) {
	filters := map[string]string{
		"bass":      "equalizer=f=54:width_type=o:width=2:g=20",
		"blown":     "acrusher=.1:1:64:0:log",
		"deep":      "atempo=4/4,asetrate=44500*2/3",
		"earrape":   "volume=12",
		"fast":      "atempo=1.63,asetrate=44100",
		"fat":       "atempo=1.6,asetrate=22100",
		"nightcore": "aresample=48000,asetrate=48000*1.25",
		"reverse":   "areverse",
		"robot":     "afftfilt=real='hypot(re,im)*sin(0)':imag='hypot(re,im)*cos(0)':win_size=512:overlap=0.75",
		"slow":      "atempo=0.7,asetrate=44100",
		"smooth":    "minterpolate='mi_mode=mci:mc_mode=aobmc:vsbmc=1:fps=120'",
		"squirrel":  "atempo=0.5,asetrate=65100",
	}
	af, ok := filters[strings.ToLower(effect)]
	if !ok {
		return nil, fmt.Errorf("efek audio '%s' tidak dikenal", effect)
	}
	tmpDir, err := os.MkdirTemp("", "nekonyan-afx-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.bin")
	outPath := filepath.Join(tmpDir, "out.mp3")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}
	_, err = runFFmpeg("-y", "-i", inPath, "-vn", "-af", af, "-c:a", "libmp3lame", "-b:a", "192k", outPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(outPath)
}

// ToMP3 extracts or converts audio/video into MP3.
func ToMP3(data []byte) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "nekonyan-mp3-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.bin")
	outPath := filepath.Join(tmpDir, "out.mp3")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}
	_, err = runFFmpeg("-y", "-i", inPath, "-vn", "-c:a", "libmp3lame", "-b:a", "192k", outPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(outPath)
}

// ToOpusPTT converts audio to OGG/Opus suitable for WhatsApp voice notes (PTT).
func ToOpusPTT(data []byte) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "nekonyan-ptt-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.bin")
	outPath := filepath.Join(tmpDir, "out.ogg")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}
	_, err = runFFmpeg("-y", "-i", inPath, "-vn", "-c:a", "libopus", "-b:a", "64k", "-vbr", "on", "-application", "voip", outPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(outPath)
}

// GIFToMP4 converts an animated GIF to WhatsApp-compatible H.264 MP4 video.
func GIFToMP4(data []byte) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "nekonyan-gif-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	inPath := filepath.Join(tmpDir, "in.gif")
	outPath := filepath.Join(tmpDir, "out.mp4")
	if err := os.WriteFile(inPath, data, 0644); err != nil {
		return nil, err
	}
	_, err = runFFmpeg("-y", "-i", inPath, "-movflags", "faststart", "-pix_fmt", "yuv420p", "-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2", "-c:v", "libx264", "-an", outPath)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(outPath)
}

// InjectWebPExif appends WhatsApp sticker EXIF chunk (packname & author) to a WebP file.
func InjectWebPExif(webp []byte, packname, author string) []byte {
	if len(webp) < 12 || string(webp[0:4]) != "RIFF" || string(webp[8:12]) != "WEBP" {
		return webp
	}
	meta := map[string]any{
		"sticker-pack-id":        "com.nekonyan.project",
		"sticker-pack-name":      packname,
		"sticker-pack-publisher": author,
		"emojis":                 []string{"🐱"},
	}
	jsonBytes, err := json.Marshal(meta)
	if err != nil {
		return webp
	}

	exifHeader := []byte{
		0x49, 0x49, 0x2A, 0x00, 0x08, 0x00, 0x00, 0x00,
		0x01, 0x00, 0x41, 0x57, 0x07, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x16, 0x00, 0x00, 0x00,
	}
	binary.LittleEndian.PutUint32(exifHeader[14:18], uint32(len(jsonBytes)))
	exifPayload := append(exifHeader, jsonBytes...)

	// Append EXIF chunk to RIFF container
	var buf bytes.Buffer
	buf.Write(webp)
	if len(webp)%2 == 1 {
		buf.WriteByte(0)
	}
	buf.WriteString("EXIF")
	var sizeBuf [4]byte
	binary.LittleEndian.PutUint32(sizeBuf[:], uint32(len(exifPayload)))
	buf.Write(sizeBuf[:])
	buf.Write(exifPayload)
	if len(exifPayload)%2 == 1 {
		buf.WriteByte(0)
	}
	out := buf.Bytes()
	// Update RIFF chunk size (total size - 8)
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	return out
}
