package seasonal

import "testing"

func TestParseItems(t *testing.T) {
	doc := `
<h1 id="Seasonal_CG">Seasonal CG</h1>
<ul class="gallery"><li class="gallerybox"><a href="/File:Ignored.png">x</a></li></ul>
<h1 id="Summer">Summer&#8206;</h1>
<h2 id="Swimsuit_Mode"><a href="/Seasonal/Swimsuit_Mode">Swimsuit Mode</a></h2>
<ul class="gallery mw-gallery-traditional">
  <li class="gallerybox">
    <div class="thumb"><span><a href="/File:Nevada_Kai_Full_Summer_2024.png" class="mw-file-description"><img src="x"></a></span></div>
    <div class="gallerytext"><a href="/Seasonal/Summer_2024#CG" title="Seasonal/Summer 2024">Nevada Kai
      2024</a></div>
  </li>
</ul>
<h2>Colaborations</h2>
<h3>Lawson</h3>
<ul class="gallery"><li class="gallerybox">
  <a href="/File:KanMusu528Lawson2019Dmg.png">x</a>
  <div class="gallerytext"><a href="/w/index.php?title=Seasonal/Late_Autumn_2019&amp;action=edit&amp;redlink=1">Kamikaze 2019 Damaged</a></div>
</li></ul>
`
	items, err := ParseItems(doc)
	if err != nil {
		t.Fatal(err)
	}
	want := []Item{
		{Category: "Summer", Event: "Swimsuit Mode", File: "Nevada Kai Full Summer 2024.png", Caption: "Nevada Kai 2024", Link: "Seasonal/Summer_2024"},
		{Category: "Summer", Event: "Lawson", File: "KanMusu528Lawson2019Dmg.png", Caption: "Kamikaze 2019 Damaged", Link: "Seasonal/Late_Autumn_2019"},
	}
	if len(items) != len(want) {
		t.Fatalf("got %d items: %+v", len(items), items)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Errorf("item %d = %+v, want %+v", i, items[i], want[i])
		}
	}
}
