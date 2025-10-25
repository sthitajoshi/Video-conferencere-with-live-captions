package main

// mockSTT pretends to transcribe audio bytes into text
// For now, it just returns a placeholder string with byte length
func mockSTT(b []byte) string {
    // TODO: replace with real STT integration later (Deepgram/Whisper)
    if len(b) == 0 {
        return ""
    }
    return "[mock] audio bytes=" + itoa(len(b))
}

func itoa(i int) string {
    // small local helper avoids extra imports
    if i == 0 {
        return "0"
    }
    neg := false
    if i < 0 {
        neg = true
        i = -i
    }
    var buf [20]byte
    pos := len(buf)
    for i > 0 {
        pos--
        buf[pos] = byte('0' + (i % 10))
        i /= 10
    }
    if neg {
        pos--
        buf[pos] = '-'
    }
    return string(buf[pos:])
}
