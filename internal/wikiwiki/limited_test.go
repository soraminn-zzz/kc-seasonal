package wikiwiki

import "testing"

func TestParse(t *testing.T) {
	doc := `
<h2>期間限定グラフィック実装状況</h2>
<table><tr><th>年末年始</th><td>曙</td></tr></table>
<h2>期間限定グラフィック</h2>
<h3>夏季限定グラフィック <a class="anchor_super"></a></h3>
<table><tbody>
<tr><th rowspan="2">2<br>0<br>1<br>5<br>年</th><td><a href="/kancolle/x"><img src="y"></a><br>Littorio(水着mode)</td><td></td></tr>
<tr><td><img src="z"><br>潮改二 (水着mode)*1</td></tr>
</tbody></table>
<h3>桃の節句・WhiteDay*2限定グラフィック</h3>
<table><tr><th>2<br>0<br>1<br>6<br>年（三周年）</th><td>曙(桃の節句mode)</td></tr></table>
<h2>イベント・コラボ限定グラフィック</h2>
<h3>なか卯コラボ限定グラフィック</h3>
<table><tr><td>赤城(親子丼mode)</td><td>宗谷(灯台補給船)(ハロウィンmode)</td></tr></table>
`
	got, err := Parse(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []Entry{
		{Group: "期間限定グラフィック", Section: "夏季", Year: 2015, Name: "Littorio", Mode: "水着mode", Order: 1},
		{Group: "期間限定グラフィック", Section: "夏季", Year: 2015, Name: "潮改二", Mode: "水着mode", Order: 2},
		{Group: "期間限定グラフィック", Section: "桃の節句・WhiteDay", Year: 2016, Name: "曙", Mode: "桃の節句mode", Order: 3},
		{Group: "イベント・コラボ限定グラフィック", Section: "なか卯コラボ", Year: 0, Name: "赤城", Mode: "親子丼mode", Order: 4},
		{Group: "イベント・コラボ限定グラフィック", Section: "なか卯コラボ", Year: 0, Name: "宗谷(灯台補給船)", Mode: "ハロウィンmode", Order: 5},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestSplitNameMode(t *testing.T) {
	cases := []struct{ in, name, mode string }{
		{"Littorio(水着mode)", "Littorio", "水着mode"},
		{"朝雲 (スリガオ海峡突入mode)", "朝雲", "スリガオ海峡突入mode"},
		{"宗谷(灯台補給船) (Xmasmode)", "宗谷(灯台補給船)", "Xmasmode"},
		{"大潮 (F作業(釣りアゲ)mode)", "大潮", "F作業(釣りアゲ)mode"},
		{"浜波 (私服お出かけmode) (バレンタイン仕様)", "浜波", "私服お出かけmode(バレンタイン仕様)"},
		{"Langley(WhiteDay mode)", "Langley", "WhiteDay mode"},
	}
	for _, c := range cases {
		name, mode, ok := splitNameMode(c.in)
		if !ok || name != c.name || mode != c.mode {
			t.Errorf("splitNameMode(%q) = %q, %q, %v", c.in, name, mode, ok)
		}
	}
	for _, bad := range []string{"長門(2)、多摩(2)、雪風", "曙(新規)、潮(2)、高波(新規)", "", "赤城"} {
		if _, _, ok := splitNameMode(bad); ok {
			t.Errorf("splitNameMode(%q) should not be an entry", bad)
		}
	}
}
