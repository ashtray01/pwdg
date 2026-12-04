//go:build windows

package win32

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

// Icon file layout constants.
const (
	// iconDirHeaderSize is sizeof(ICONDIR).
	iconDirHeaderSize = 6
	// iconDirEntrySize is sizeof(ICONDIRENTRY).
	iconDirEntrySize = 16
	// iconType marks a resource as an icon rather than a cursor.
	iconType = 1
	// iconResourceVersion is the dwVer expected by CreateIconFromResourceEx.
	iconResourceVersion = 0x00030000
	// lrDefaultColor keeps the icon's own colors (LR_DEFAULTCOLOR).
	lrDefaultColor = 0x00000000
	// maxIconDimension is the largest dimension an ICONDIRENTRY can encode;
	// a stored zero stands for 256.
	maxIconDimension = 256
	// smCxSmallIcon is SM_CXSMICON.
	smCxSmallIcon = 49
)

// Icon procedures.
var (
	procCreateIconFromResourceEx = modUser32.NewProc("CreateIconFromResourceEx")
	procDestroyIcon              = modUser32.NewProc("DestroyIcon")
	procGetSystemMetrics         = modUser32.NewProc("GetSystemMetrics")
)

// iconDirEntry describes one image inside an .ico file.
type iconDirEntry struct {
	width  int
	height int
	size   uint32
	offset uint32
}

// LoadIconFromICO creates an HICON from the contents of an .ico file. It picks
// the image that fits the system small-icon size, which keeps the tray icon
// crisp at the current DPI. The caller owns the returned icon and must release
// it with DestroyIcon.
func LoadIconFromICO(data []byte) (uintptr, error) {
	return LoadIconFromICOSize(data, systemSmallIconSize())
}

// LoadIconFromICOSize is LoadIconFromICO with an explicit target size, used for
// the window icon (ICON_BIG), which the shell draws at 32 px.
func LoadIconFromICOSize(data []byte, target int) (uintptr, error) {
	entries, err := parseIconDirectory(data)
	if err != nil {
		return 0, err
	}
	entry := pickIconEntry(entries, target)

	if err := resolve(procCreateIconFromResourceEx); err != nil {
		return 0, err
	}
	// LazyProc.Call is declared //go:uintptrescapes, so data stays alive and
	// unmoved for the duration of the call.
	hicon, _, lastErr := procCreateIconFromResourceEx.Call(
		uintptr(unsafe.Pointer(&data[entry.offset])),
		uintptr(entry.size),
		1, // fIcon: the resource is an icon, not a cursor.
		iconResourceVersion,
		uintptr(entry.width),
		uintptr(entry.height),
		lrDefaultColor,
	)
	if hicon == 0 {
		return 0, callError("CreateIconFromResourceEx", lastErr)
	}
	return hicon, nil
}

// DestroyIcon releases an icon created by LoadIconFromICO. It reports whether
// the handle was destroyed.
func DestroyIcon(icon uintptr) bool {
	if icon == 0 {
		return false
	}
	if err := resolve(procDestroyIcon); err != nil {
		return false
	}
	ok, _, _ := procDestroyIcon.Call(icon)
	return ok != 0
}

// parseIconDirectory validates the .ico header and returns the images that are
// fully contained in data.
func parseIconDirectory(data []byte) ([]iconDirEntry, error) {
	if len(data) < iconDirHeaderSize {
		return nil, fmt.Errorf("LoadIconFromICO: %d bytes is too short for an icon directory", len(data))
	}
	reserved := binary.LittleEndian.Uint16(data[0:2])
	imageType := binary.LittleEndian.Uint16(data[2:4])
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if reserved != 0 || imageType != iconType {
		return nil, fmt.Errorf("LoadIconFromICO: not an icon file (reserved=%d, type=%d)", reserved, imageType)
	}
	if count == 0 {
		return nil, fmt.Errorf("LoadIconFromICO: icon directory is empty")
	}
	if len(data) < iconDirHeaderSize+count*iconDirEntrySize {
		return nil, fmt.Errorf("LoadIconFromICO: truncated icon directory")
	}

	entries := make([]iconDirEntry, 0, count)
	for i := 0; i < count; i++ {
		base := iconDirHeaderSize + i*iconDirEntrySize
		raw := data[base : base+iconDirEntrySize]
		entry := iconDirEntry{
			width:  iconDimension(raw[0]),
			height: iconDimension(raw[1]),
			size:   binary.LittleEndian.Uint32(raw[8:12]),
			offset: binary.LittleEndian.Uint32(raw[12:16]),
		}
		// Skip empty images and entries whose payload lies outside data.
		if entry.size == 0 || uint64(entry.offset)+uint64(entry.size) > uint64(len(data)) {
			continue
		}
		entries = append(entries, entry)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("LoadIconFromICO: no usable image in icon directory")
	}
	return entries, nil
}

// iconDimension decodes a width or height byte of an ICONDIRENTRY; a stored
// zero stands for 256 pixels.
func iconDimension(raw byte) int {
	if raw == 0 {
		return maxIconDimension
	}
	return int(raw)
}

// pickIconEntry returns the entry that fits target pixels best. Lower scores
// are better; see iconFitScore.
func pickIconEntry(entries []iconDirEntry, target int) iconDirEntry {
	best := entries[0]
	bestScore := iconFitScore(best, target)
	for _, entry := range entries[1:] {
		if score := iconFitScore(entry, target); score < bestScore {
			best, bestScore = entry, score
		}
	}
	return best
}

// iconFitScore ranks an entry against target pixels. Images at least as large
// as target always rank ahead of smaller ones, so the tray icon is never
// produced by upscaling a smaller image.
func iconFitScore(entry iconDirEntry, target int) int {
	size := entry.width
	if entry.height > size {
		size = entry.height
	}
	if size >= target {
		return size - target
	}
	return target - size + maxIconDimension
}

// systemSmallIconSize returns the width of a small icon at the current DPI,
// falling back to 16 pixels when the metric is unavailable.
func systemSmallIconSize() int {
	const fallback = 16
	if err := resolve(procGetSystemMetrics); err != nil {
		return fallback
	}
	size, _, _ := procGetSystemMetrics.Call(smCxSmallIcon)
	if size == 0 || size > maxIconDimension {
		return fallback
	}
	return int(size)
}
