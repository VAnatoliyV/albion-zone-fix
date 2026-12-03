package ocr

import (
	"reflect"
	"testing"
)

func TestMergeName(t *testing.T) {
	names := []string{"Fleos-Aluttum", "Pasos-Avosam", "Stonemouth Southbluff"}
	for _, c := range []struct {
		name        string
		base, other []string
		want        []string
		changed     bool
	}{
		{"v6 не узнала — как было", []string{"Путь Авалона в", "Fleos-Aiuttum", "Закроется через 6 ч 26 м"}, []string{"TlyTb ABanOHa B", "Fleos-Aiuttum"},
			[]string{"Путь Авалона в", "Fleos-Aiuttum", "Закроется через 6 ч 26 м"}, false},
		{"строка после признака — заменяем", []string{"Путь Авалона в", "Fleos-Aiuttum", "Закроется через 6 ч 26 м"}, []string{"TlyTb ABanOHa B", "Fleos-Aluttum"},
			[]string{"Путь Авалона в", "Fleos-Aluttum", "Закроется через 6 ч 26 м"}, true},
		{"v5 узнала другое — верим v6", []string{"Путь Авалона в", "Pasos-Avosam", "7 ч 05 м"}, []string{"Fleos-Aluttum"},
			[]string{"Путь Авалона в", "Fleos-Aluttum", "7 ч 05 м"}, true},
		{"одинаково — без изменений", []string{"Путь Авалона в", "Fleos-Aluttum"}, []string{"Fleos-Aluttum"},
			[]string{"Путь Авалона в", "Fleos-Aluttum"}, false},
		{"после признака время — вставляем", []string{"Путь Авалона в", "Закроется через 6 ч 26 м"}, []string{"Fleos-Aluttum"},
			[]string{"Путь Авалона в", "Fleos-Aluttum", "Закроется через 6 ч 26 м"}, true},
		{"нет признака — как было", []string{"нет", "7/7"}, []string{"Fleos-Aluttum"},
			[]string{"нет", "7/7"}, false},
	} {
		got, note := MergeName(c.base, c.other, names)
		if !reflect.DeepEqual(got, c.want) || (note != "") != c.changed {
			t.Errorf("%s: %q (%q), ждали %q", c.name, got, note, c.want)
		}
	}
}
