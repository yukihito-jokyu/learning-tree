package voice

// Engines は、選べるエンジンを、声の画面に並べる順で返す。
func Engines() []Engine {
	return []Engine{EngineVoxCPM2, EngineOmniVoice, EngineVoicevox}
}

// Clones は、録音から声を作れるエンジンかを返す。VOICEVOX は録音から声を作れない（設計書の「声を登録する」）。
func (e Engine) Clones() bool {
	return e == EngineVoxCPM2 || e == EngineOmniVoice
}
