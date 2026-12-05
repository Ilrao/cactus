package display

import "math"

// HDR es lo que el monitor declara en su EDID (bloque "HDR Static
// Metadata" de la extensión CTA-861).
type HDR struct {
	Supported bool     `json:"supported"`
	Formats   []string `json:"formats"`
	MaxNits   int      `json:"maxNits"`
}

// ParseHDR busca el bloque de HDR en las extensiones CTA del EDID.
func ParseHDR(edid []byte) HDR {
	h := HDR{Formats: []string{}}
	for off := 128; off+128 <= len(edid); off += 128 {
		ext := edid[off : off+128]
		if ext[0] != 0x02 { // solo extensiones CTA-861
			continue
		}
		end := int(ext[2]) // donde terminan los bloques de datos
		if end < 4 || end > 127 {
			continue
		}
		for i := 4; i < end; {
			tag, n := ext[i]>>5, int(ext[i]&0x1f)
			if i+1+n > end {
				break
			}
			// Bloque extendido (7) con etiqueta 6: HDR Static Metadata.
			if tag == 7 && n >= 3 && ext[i+1] == 6 {
				eotf := ext[i+2]
				if eotf&0x04 != 0 {
					h.Formats = append(h.Formats, "HDR10")
				}
				if eotf&0x08 != 0 {
					h.Formats = append(h.Formats, "HLG")
				}
				h.Supported = len(h.Formats) > 0
				if n >= 4 && ext[i+4] != 0 {
					// Luminancia máxima: 50 · 2^(valor/32) cd/m².
					h.MaxNits = int(math.Round(50 * math.Pow(2, float64(ext[i+4])/32)))
				}
			}
			i += 1 + n
		}
	}
	return h
}
