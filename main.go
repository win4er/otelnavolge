package main

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
)

// RoomImage представляет фотографию интерьера
type RoomImage struct {
	URL         string
	Description string
}

// Room представляет информацию о номере
type Room struct {
	ID             string
	Name           string
	Description    string
	MainImage      string
	Capacity       string
	Area           string
	BedType        string
	YandexURL      string
	Features       []string
	InteriorImages []RoomImage
}

// Service представляет информацию об услуге
type Service struct {
	Name        string
	Description string
	Icon        string
}

// PageData представляет данные для шаблонов
type PageData struct {
	Title    string
	Rooms    []Room
	Services []Service
}

const yandexBaseURL = "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/"

func main() {
	// Обслуживание статических файлов
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Обработчики маршрутов
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/rooms", roomsHandler)
	http.HandleFunc("/services", servicesHandler)
	http.HandleFunc("/contacts", contactsHandler)

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	templatesDir := "templates"
	
	tmplFiles := []string{
		filepath.Join(templatesDir, "layout.html"),
		filepath.Join(templatesDir, tmpl+".html"),
	}

	funcMap := template.FuncMap{
		"eq": func(a, b interface{}) bool { return a == b },
	}

	t, err := template.New("layout.html").Funcs(funcMap).ParseFiles(tmplFiles...)
	if err != nil {
		log.Printf("Ошибка парсинга шаблонов: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	err = t.Execute(w, data)
	if err != nil {
		log.Printf("Ошибка выполнения шаблона: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
	}
}

func generateRoomImages(roomID string, count int) []RoomImage {
	images := []RoomImage{}
	for i := 1; i <= count; i++ {
		images = append(images, RoomImage{
			URL:         "/static/images/rooms/" + roomID + "/" + roomID + "-" + strconv.Itoa(i) + ".webp",
			Description: "Фото " + strconv.Itoa(i),
		})
	}
	return images
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := PageData{
		Title: "Главная",
	}
	renderTemplate(w, "index", data)
}

func roomsHandler(w http.ResponseWriter, r *http.Request) {
	rooms := []Room{
		{
			ID:             "1",
			Name:           "Двухместный номер",
			Description:    "Просторный номер с одной большой двуспальной кроватью. Душевая кабина, телевизор, холодильник.",
			MainImage:      "/static/images/rooms/1/1-1.webp",
			Capacity:       "2 гостя",
			Area:           "18 м²",
			BedType:        "1 двуспальная кровать",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi", "Фен"},
			InteriorImages: generateRoomImages("1", 9),
		},
		{
			ID:             "2",
			Name:           "Трехместный номер",
			Description:    "Компактный номер с тремя одноместными кроватями. Душевая кабина, телевизор, холодильник.",
			MainImage:      "/static/images/rooms/2/2-1.webp",
			Capacity:       "3 гостя",
			Area:           "15 м²",
			BedType:        "3 одноместные кровати",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi"},
			InteriorImages: generateRoomImages("2", 3),
		},
		{
			ID:             "3",
			Name:           "Улучшенный двухместный номер",
			Description:    "Просторный номер с двумя одноместными кроватями и дополнительными удобствами.",
			MainImage:      "/static/images/rooms/3/3-1.webp",
			Capacity:       "2 гостя",
			Area:           "22 м²",
			BedType:        "2 одноместные кровати",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi", "Кондиционер"},
			InteriorImages: generateRoomImages("3", 5),
		},
		{
			ID:             "4",
			Name:           "Семейный люкс",
			Description:    "Просторный номер для семьи. Большая двуспальная кровать, диван и кресло для отдыха.",
			MainImage:      "/static/images/rooms/4/4-1.webp",
			Capacity:       "4 гостя",
			Area:           "35 м²",
			BedType:        "1 двуспальная кровать + диван + кресло",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi", "Кондиционер", "Микроволновая печь", "Диван", "Кресло"},
			InteriorImages: generateRoomImages("4", 13),
		},
		{
			ID:             "5",
			Name:           "Одноместный номер",
			Description:    "Уютный номер с одной одноместной кроватью. Душевая кабина, телевизор, холодильник.",
			MainImage:      "/static/images/rooms/5/5-1.webp",
			Capacity:       "1 гость",
			Area:           "15 м²",
			BedType:        "1 одноместная кровать",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi", "Фен"},
			InteriorImages: generateRoomImages("5", 2),
		},
		{
			ID:             "6",
			Name:           "Двухместный номер",
			Description:    "Номер с двумя удобными кроватями. Душевая кабина, телевизор, холодильник.",
			MainImage:      "/static/images/rooms/6/6-1.webp",
			Capacity:       "2 гостя",
			Area:           "24 м²",
			BedType:        "2 кровати",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi"},
			InteriorImages: generateRoomImages("6", 4),
		},
		{
			ID:             "7",
			Name:           "Двухместный номер",
			Description:    "Вместительный номер с одной большой двуспальной кроватью. Душевая кабина, телевизор, холодильник.",
			MainImage:      "/static/images/rooms/7/7-1.webp",
			Capacity:       "2 гостя",
			Area:           "25 м²",
			BedType:        "1 двуспальная кровать",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi"},
			InteriorImages: generateRoomImages("7", 2),
		},
		{
			ID:             "8",
			Name:           "Дом с двумя спальнями, сауной и кухней",
			Description:    "Отдельно стоящий двухэтажный дом. Две спальни с кроватями, сауна, кухня-гостиная.",
			MainImage:      "/static/images/rooms/8/8-1.webp",
			Capacity:       "4 гостя",
			Area:           "80 м²",
			BedType:        "2 кровати в каждой спальне",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Сауна", "Полностью оборудованная кухня", "Две спальни", "Гостиная", "Телевизоры в каждой комнате", "Wi-Fi", "Мангал на территории", "Площадка для пикника"},
			InteriorImages: generateRoomImages("8", 9),
		},
		{
			ID:             "9",
			Name:           "Одноместный номер (2 места)",
			Description:    "Компактный и уютный номер с двумя одноместными кроватями.",
			MainImage:      "/static/images/rooms/9/9-1.webp",
			Capacity:       "2 гостя",
			Area:           "15 м²",
			BedType:        "2 одноместные кровати",
			YandexURL:      yandexBaseURL,
			Features:       []string{"Душевая кабина", "Телевизор", "Холодильник", "Wi-Fi"},
			InteriorImages: generateRoomImages("9", 3),
		},
	}

	data := PageData{
		Title: "Номера",
		Rooms: rooms,
	}
	renderTemplate(w, "rooms", data)
}

func servicesHandler(w http.ResponseWriter, r *http.Request) {
	services := []Service{
		{
			Name:        "Общая кухня с холодильником",
			Description: "Полностью оборудованная кухня с холодильником, микроволновкой, посудой и чайником. Чай и кофе бесплатно.",
			Icon:        "🍳",
		},
		{
			Name:        "Бесплатный Wi-Fi",
			Description: "Высокоскоростной интернет на всей территории гостевого дома.",
			Icon:        "📶",
		},
		{
			Name:        "Парковка",
			Description: "Бесплатная открытая парковка для гостей на территории.",
			Icon:        "🅿️",
		},
		{
			Name:        "Первая пляжная линия",
			Description: "Пляж с чистым песком находится прямо через дорогу от дома.",
			Icon:        "🏖️",
		},
		{
			Name:        "Сад и площадка для пикника",
			Description: "Место для отдыха на природе с мангалом и садом.",
			Icon:        "🌳",
		},
		{
			Name:        "Баня",
			Description: "В отдельном доме.",
			Icon:        "🧖",
		},
		{
			Name:        "Круглосуточная регистрация",
			Description: "Администрация работает круглосуточно, заезд в любое время.",
			Icon:        "🕐",
		},
		{
			Name:        "Телевизор в номере",
			Description: "В каждом номере есть телевизор с плоским экраном.",
			Icon:        "📺",
		},
		{
			Name:        "Холодильник в номере",
			Description: "Индивидуальный холодильник в каждом номере.",
			Icon:        "🧊",
		},
		{
			Name:        "Фен",
			Description: "Фен в ванной комнате каждого номера.",
			Icon:        "💨",
		},
		{
			Name:        "Магазин рядом",
			Description: "Магазин 'Магнит' работает круглосуточно рядом с отелем.",
			Icon:        "🏪",
		},
		{
			Name:        "Трансфер",
			Description: "Организация трансфера от/до вокзала и аэропорта (по запросу).",
			Icon:        "🚗",
		},
	}

	data := PageData{
		Title:    "Услуги",
		Services: services,
	}
	renderTemplate(w, "services", data)
}

func contactsHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title: "Контакты",
	}
	renderTemplate(w, "contacts", data)
}
