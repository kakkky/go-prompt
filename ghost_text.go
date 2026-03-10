package prompt

import "strings"

// PlaceholderSegment はプレースホルダ型セグメント。何か入力があれば消費される。
type PlaceholderSegment string

// SeparatorSegment はセパレータ型セグメント。指定文字が入力されるまで消費されない。
type SeparatorSegment string

// FixedSegment は固定セグメント。ユーザーの入力に関わらず常にゴーストテキストとして表示され続ける。
type FixedSegment string

// GhostSegment は PlaceholderSegment、SeparatorSegment または FixedSegment のみを受け付けるマーカー。
type GhostSegment interface{ _ghostSegment() }

func (PlaceholderSegment) _ghostSegment() {}
func (SeparatorSegment) _ghostSegment()   {}
func (FixedSegment) _ghostSegment()       {}

// GhostTextAppender は関数引数ヒントなどのセグメント型ゴーストテキストを管理する構造体。
// セグメントを順番に連結したものが全体のヒント文字列になる。
// ユーザーが各セグメントを「打ち終える」と、そのセグメントが先頭から順に消えていく。
//
// 使用例（2引数の関数、閉じ括弧を常に残す場合）:
//
//	gh := prompt.NewGhostTextAppender("", ")",
//	    prompt.PlaceholderSegment("str string"),  // 1つ目の引数を打ち始めると消える
//	    prompt.SeparatorSegment(","),              // カンマを打つと消える
//	    prompt.PlaceholderSegment("integer int"),  // 2つ目の引数を打ち始めると消える
//	)
type GhostTextAppender struct {
	segments []GhostSegment // 各セグメント
}

// NewGhostTextAppender は GhostTextAppender を生成する。
//   - segs: PlaceholderSegment または SeparatorSegment のキャストで作成したセグメントの列。
func NewGhostTextAppender(segs ...GhostSegment) *GhostTextAppender {
	return &GhostTextAppender{segments: segs}
}

// Build は d の入力状態に応じて表示すべきセグメント列を返す。
// suggestText には対応する Suggest.Text を渡す。
// FixedSegment は通常色、Placeholder/SeparatorSegment はゴースト色でレンダラーが描画する。
// tbf が空の場合（completing モード用）は常にフルセグメント列を返す。
// 表示不要な場合は nil を返す。
func (g *GhostTextAppender) Build(d Document, suggestText string) []GhostSegment {
	tbf := d.TextBeforeCursor()
	var consumed int
	if tbf != "" {
		idx := strings.Index(tbf, suggestText)
		if idx < 0 {
			return nil
		}
		input := tbf[idx+len(suggestText):]
	outer:
		for _, seg := range g.segments {
			if input == "" {
				break
			}
			switch v := seg.(type) {
			case FixedSegment:
				continue // 固定セグメントは消費されない
			case PlaceholderSegment: // 何か入力があれば消費（input は進めない）
				_ = v
			case SeparatorSegment:
				sepIdx := strings.Index(input, string(v))
				if sepIdx < 0 {
					break outer
				}
				input = strings.TrimLeft(input[sepIdx+len(string(v)):], " \t")
			}
			consumed++
		}
	}
	return g.remainingSegments(consumed)
}

// remainingSegments は consumed 個の非固定セグメントをスキップした残りを返す。
func (g *GhostTextAppender) remainingSegments(consumed int) []GhostSegment {
	var result []GhostSegment
	skipped := 0
	for _, s := range g.segments {
		doneSkipping := skipped >= consumed
		switch s.(type) {
		case FixedSegment:
			result = append(result, s)
		default:
			if doneSkipping {
				result = append(result, s)
			} else {
				skipped++
			}
		}
	}
	return result
}
