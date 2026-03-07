package prompt

import "strings"

// PlaceholderSegment はプレースホルダ型セグメント。何か入力があれば消費される。
type PlaceholderSegment string

// SeparatorSegment はセパレータ型セグメント。指定文字が入力されるまで消費されない。
type SeparatorSegment string

// GhostSegment は PlaceholderSegment または SeparatorSegment のみを受け付けるマーカー。
type GhostSegment interface{ _ghostSegment() }

func (PlaceholderSegment) _ghostSegment() {}
func (SeparatorSegment) _ghostSegment()   {}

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
	prefix   string         // Suggest.Text の直後に来るトリガー文字列（例: "("）
	segments []GhostSegment // 各セグメント
	suffix   string         // セグメントの消費状況に関わらず常に末尾に表示される文字列
}

// NewGhostTextAppender は GhostTextAppender を生成する。
//   - prefix: Suggest.Text の直後に来るトリガー文字列（例: "("）。不要なら空文字列を渡す。
//   - suffix: 常に末尾に残り続ける文字列（例: ")"）。不要なら空文字列を渡す。
//   - segs: PlaceholderSegment または SeparatorSegment のキャストで作成したセグメントの列。
func NewGhostTextAppender(prefix, suffix string, segs ...GhostSegment) *GhostTextAppender {
	return &GhostTextAppender{prefix: prefix, segments: segs, suffix: suffix}
}

// Build は d の入力状態に応じて表示すべきゴーストテキスト文字列を返す。
// suggestText には対応する Suggest.Text を渡す。
// tbf が空の場合（completing モード用）は常にフルヒントを返す。
// 表示不要な場合は空文字列を返す。
func (g *GhostTextAppender) Build(d Document, suggestText string) string {
	joinTexts := func(segs []GhostSegment) string {
		var b strings.Builder
		for _, s := range segs {
			switch v := s.(type) {
			case PlaceholderSegment:
				b.WriteString(string(v))
			case SeparatorSegment:
				b.WriteString(string(v))
			}
		}
		return b.String()
	}
	// カーソルより前のテキストを取得
	tbf := d.TextBeforeCursor()
	if tbf == "" {
		return g.prefix + joinTexts(g.segments) + g.suffix
	}

	fullPrefix := suggestText + g.prefix

	// tbf に fullPrefix が含まれていない場合はゴーストを表示しない
	// （例: ユーザーが "(" を打っていない、あるいは Suggest.Text と違うものを打っている）
	idx := strings.Index(tbf, fullPrefix)
	if idx < 0 {
		return ""
	}

	// input = 引数として打った部分（fullPrefix より後ろ）
	// セグメントを先頭から順に照合し、入力が進んでいれば consumed を加算する。
	// 消費できなくなった時点で止まり、segments[consumed:] がゴーストとして表示される。
	input := tbf[idx+len(fullPrefix):]
	consumed := 0
outer:
	for _, seg := range g.segments {
		if input == "" {
			break
		}
		switch v := seg.(type) {
		case PlaceholderSegment: // 何か入力があれば消費（input は進めない）
		case SeparatorSegment:
			// input にセパレータ文字（例: ","）があれば消費し、input をその直後に進める。
			// なければここで止まる（カンマより後ろのセグメントは消費しない）。
			idx := strings.Index(input, string(v))
			if idx < 0 {
				break outer
			}
			input = strings.TrimLeft(input[idx+len(string(v)):], " \t")
		}
		consumed++
	}
	return joinTexts(g.segments[consumed:]) + g.suffix
}
