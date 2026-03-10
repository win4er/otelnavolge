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
	Price          string
	MainImage      string
	Capacity       string
	Area           string
	BedType        string
	YandexURL      string    // Ссылка на Яндекс.Путешествия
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
	Today    string
	Checkin  string
	Checkout string
}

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
	// Путь к папке templates
	templatesDir := "templates"
	
	// Создаем шаблон с функциями
	tmplFiles := []string{
		filepath.Join(templatesDir, "layout.html"),
		filepath.Join(templatesDir, tmpl+".html"),
	}

	// Добавляем функции для шаблонов
	funcMap := template.FuncMap{
		"eq": func(a, b interface{}) bool { return a == b },
		"add": func(a, b int) int { return a + b },
		"seq": func(n int) []int {
			seq := make([]int, n)
			for i := 0; i < n; i++ {
				seq[i] = i + 1
			}
			return seq
		},
	}

	// Парсим файлы шаблонов
	t, err := template.New("layout.html").Funcs(funcMap).ParseFiles(tmplFiles...)
	if err != nil {
		log.Printf("Ошибка парсинга шаблонов: %v", err)
		http.Error(w, "Внутренняя ошибка сервера", http.StatusInternalServerError)
		return
	}

	// Выполняем шаблон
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

func roomsHandler(w http.ResponseWriter, r *http.Request) {
	// Реальные номера с Яндекс.Путешествий
	rooms := []Room{
		{
			ID:          "1",
			Name:        "Двухместный номер",
			Description: "Уютный номер с двумя односпальными кроватями. Душевая кабина, телевизор, холодильник.",
			Price:       "2 500 ₽/ночь",
			MainImage:   "/static/images/rooms/1/1-1.webp",
			Capacity:    "2 гостя",
			Area:        "18 м²",
			BedType:     "2 односпальные кровати",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=2&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
				"Фен",
			},
			InteriorImages: generateRoomImages("1", 9),
		},
		{
			ID:          "2",
			Name:        "Полуторный номер стандарт",
			Description: "Компактный номер для одного гостя. Всё необходимое для комфортного проживания.",
			Price:       "2 500 ₽/ночь",
			MainImage:   "/static/images/rooms/2/2-1.webp",
			Capacity:    "1 гость",
			Area:        "15 м²",
			BedType:     "1 односпальная кровать",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=1&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
			},
			InteriorImages: generateRoomImages("2", 3),
		},
		{
			ID:          "3",
			Name:        "Улучшенный двухместный номер",
			Description: "Просторный номер с дополнительными удобствами.",
			Price:       "3 500 ₽/ночь",
			MainImage:   "/static/images/rooms/3/3-1.webp",
			Capacity:    "2 гостя",
			Area:        "22 м²",
			BedType:     "2 односпальные кровати",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=2&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
				"Кондиционер",
			},
			InteriorImages: generateRoomImages("3", 5),
		},
		{
			ID:          "4",
			Name:        "Семейный люкс",
			Description: "Просторный номер для семьи с детьми.",
			Price:       "4 500 ₽/ночь",
			MainImage:   "/static/images/rooms/4/4-1.webp",
			Capacity:    "4 гостя",
			Area:        "35 м²",
			BedType:     "2 двуспальные кровати",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=4&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
				"Кондиционер",
				"Микроволновая печь",
			},
			InteriorImages: generateRoomImages("4", 13),
		},
		{
			ID:          "5",
			Name:        "Двухместный номер с кроватью king-size",
			Description: "Романтичный номер с большой двуспальной кроватью.",
			Price:       "3 000 ₽/ночь",
			MainImage:   "/static/images/rooms/5/5-1.webp",
			Capacity:    "2 гостя",
			Area:        "24 м²",
			BedType:     "1 двуспальная кровать",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=2&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
				"Фен",
			},
			InteriorImages: generateRoomImages("5", 2),
		},
		{
			ID:          "6",
			Name:        "Трехместный номер",
			Description: "Номер для компании из трех человек.",
			Price:       "3 500 ₽/ночь",
			MainImage:   "/static/images/rooms/6/6-1.webp",
			Capacity:    "3 гостя",
			Area:        "24 м²",
			BedType:     "3 односпальные кровати",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=3&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
			},
			InteriorImages: generateRoomImages("6", 4),
		},
		{
			ID:          "7",
			Name:        "Четырехместный номер",
			Description: "Вместительный номер для большой компании.",
			Price:       "4 000 ₽/ночь",
			MainImage:   "/static/images/rooms/7/7-1.webp",
			Capacity:    "4 гостя",
			Area:        "25 м²",
			BedType:     "4 односпальные кровати",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=4&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
			},
			InteriorImages: generateRoomImages("7", 2),
		},
		{
			ID:          "8",
			Name:        "Дом с двумя спальнями, сауной и кухней",
			Description: "Отдельно стоящий двухэтажный дом. Сауна, кухня-гостиная, две спальни на втором этаже.",
			Price:       "8 000 ₽/ночь",
			MainImage:   "/static/images/rooms/8/8-1.webp",
			Capacity:    "6 гостей",
			Area:        "80 м²",
			BedType:     "1 двуспальная + 1 диван-кровать + 2 односпальные",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=6&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Сауна",
				"Полностью оборудованная кухня",
				"Две спальни",
				"Гостиная",
				"Телевизоры в каждой комнате",
				"Wi-Fi",
				"Мангал на территории",
				"Площадка для пикника",
			},
			InteriorImages: generateRoomImages("8", 9),
		},
		{
			ID:          "9",
			Name:        "Одноместный номер",
			Description: "Компактный и уютный номер для одного гостя.",
			Price:       "2 000 ₽/ночь",
			MainImage:   "/static/images/rooms/9/9-1.webp",
			Capacity:    "1 гость",
			Area:        "15 м²",
			BedType:     "1 односпальная кровать",
			YandexURL:   "https://travel.yandex.ru/hotels/rybinsk/gostevoi-dom-na-volge/?adults=1&checkinDate=2026-03-15&checkoutDate=2026-03-16",
			Features: []string{
				"Душевая кабина",
				"Телевизор",
				"Холодильник",
				"Wi-Fi",
			},
			InteriorImages: generateRoomImages("9", 3),
		},
	}

	data := PageData{
		Title: "Номера",
		Rooms: rooms,
	}
	renderTemplate(w, "rooms", data)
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

func servicesHandler(w http.ResponseWriter, r *http.Request) {
	services := []Service{
		{
			Name:        "Общая кухня с холодильником",
			Description: "Полностью оборудованная кухня с холодильником, микроволновкой, посудой и чайником",
			Icon:        "🍳",
		},
		{
			Name:        "Бесплатный Wi-Fi",
			Description: "Высокоскоростной интернет на всей территории",
			Icon:        "📶",
		},
		{
			Name:        "Парковка",
			Description: "Бесплатная открытая парковка для гостей",
			Icon:        "🅿️",
		},
		{
			Name:        "Первая пляжная линия",
			Description: "Пляж с чистым песком прямо через дорогу",
			Icon:        "🏖️",
		},
		{
			Name:        "Сад и площадка для пикника",
			Description: "Место для отдыха на природе с мангалом",
			Icon:        "🌳",
		},
		{
			Name:        "Сауна",
			Description: "В отдельном доме и некоторых номерах",
			Icon:        "🧖",
		},
		{
			Name:        "Круглосуточная регистрация",
			Description: "Администрация работает 24/7",
			Icon:        "🕐",
		},
		{
			Name:        "Телевизор в номере",
			Description: "В каждом номере есть телевизор",
			Icon:        "📺",
		},
		{
			Name:        "Холодильник в номере",
			Description: "Индивидуальный холодильник в каждом номере",
			Icon:        "🧊",
		},
		{
			Name:        "Фен",
			Description: "Фен в ванной комнате",
			Icon:        "💨",
		},
		{
			Name:        "Магазин рядом",
			Description: "Магнит работает круглосуточно рядом с отелем",
			Icon:        "🏪",
		},
		{
			Name:        "Трансфер",
			Description: "Организация трансфера (по запросу)",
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
