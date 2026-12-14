package engine

// frameMillis is the length of one frame at the Fastest game speed every replay uses. It, not
// EconomyEveryFrames, turns frames into the seconds a player sees: 24 frames are 1.008 s.
const frameMillis = 42

// Second is the game second a frame falls in, the same clock as the replay's commands.
func Second(frame int32) int { return int(int64(frame) * frameMillis / 1000) }

// FrameAt is the first frame of a game second, so Second(FrameAt(s)) == s.
func FrameAt(second int) int32 { return int32((int64(second)*1000 + frameMillis - 1) / frameMillis) }
