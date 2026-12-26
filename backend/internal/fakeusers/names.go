package fakeusers

var firstNames = []string{
	"Ahmet", "Ali", "Aslı", "Ayşe", "Burak", "Can", "Cem", "Çağla", "Deniz",
	"Derya", "Ebru", "Elif", "Emre", "Fatma", "Gizem", "Gül", "Hakan", "Hasan",
	"Hüseyin", "Işıl", "İbrahim", "Kemal", "Mehmet", "Melis", "Merve", "Murat",
	"Mustafa", "Onur", "Ömer", "Özge", "Pınar", "Selin", "Serkan", "Şükrü",
	"Tolga", "Umut", "Ümit", "Yasemin", "Zehra", "Zeynep",
}

var lastNames = []string{
	"Acar", "Akın", "Aksoy", "Arslan", "Aslan", "Avcı", "Aydın", "Bulut",
	"Çelik", "Çetin", "Demir", "Doğan", "Erdoğan", "Güler", "Güneş", "Kaplan",
	"Kara", "Kaya", "Keskin", "Kılıç", "Koç", "Korkmaz", "Kurt", "Özdemir",
	"Özkan", "Öztürk", "Polat", "Şahin", "Şen", "Şimşek", "Taş", "Tekin",
	"Turan", "Ünal", "Yalçın", "Yavuz", "Yıldırım", "Yıldız", "Yılmaz", "Yüksel",
}

// largestCities have roughly their real share of the population. Everyone else is
// spread evenly over all 81 cities.
var largestCities = []struct {
	name    string
	percent int
}{
	{"İstanbul", 18},
	{"Ankara", 7},
	{"İzmir", 5},
	{"Bursa", 4},
	{"Antalya", 3},
	{"Konya", 3},
	{"Adana", 3},
	{"Şanlıurfa", 3},
	{"Gaziantep", 3},
	{"Kocaeli", 2},
}
