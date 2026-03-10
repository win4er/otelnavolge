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

func generateRoomImages(roomID string, count int, startFrom int) []RoomImage {
	images := []RoomImage{}
	for i := 0; i < count; i++ {
		imageNum := startFrom + i
		images = append(images, RoomImage{
			URL:         "/static/images/rooms/" + roomID + "/" + roomID + "-" + strconv.Itoa(imageNum) + ".webp",
			Description: "Фото " + strconv.Itoa(imageNum),
		})
	}
	return images
}

func roomsHandler(w http.ResponseWriter, r *http.Request) {
	rooms := []Room{
		{
			ID:          "1",
			Name:        "Стандарт",
			Description: "Уютный номер с видом на город. Идеальный выбор для комфортного проживания.",
			Price:       "3 500 ₽/ночь",
			MainImage:   "/static/images/rooms/1/1-1.webp",
			Capacity:    "2 гостя",
			Area:        "25 м²",
			BedType:     "Двуспальная кровать или две односпальные",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Телевизор с плоским экраном",
				"Кондиционер",
				"Сейф",
				"Ванная комната с душем",
				"Фен",
				"Халаты и тапочки",
			},
			InteriorImages: generateRoomImages("1", 9, 1),
		},
		{
			ID:          "2",
			Name:        "Комфорт",
			Description: "Просторный номер с улучшенной планировкой и дополнительными удобствами.",
			Price:       "4 500 ₽/ночь",
			MainImage:   "/static/images/rooms/2/2-1.webp",
			Capacity:    "2 гостя",
			Area:        "35 м²",
			BedType:     "Большая двуспальная кровать",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Телевизор с плоским экраном",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция",
				"Сейф",
				"Ванная комната с душем и ванной",
				"Фен",
				"Халаты и тапочки",
			},
			InteriorImages: generateRoomImages("2", 3, 1),
		},
		{
			ID:          "3",
			Name:        "Люкс",
			Description: "Роскошный номер с панорамным видом на Волгу и премиальными удобствами.",
			Price:       "6 500 ₽/ночь",
			MainImage:   "/static/images/rooms/3/3-1.webp",
			Capacity:    "3 гостя",
			Area:        "50 м²",
			BedType:     "Королевская кровать + диван",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Два телевизора с плоским экраном",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция с капсульной кофеваркой",
				"Сейф",
				"Джакузи",
				"Отдельная душевая кабина",
				"Фен",
				"Халаты и тапочки",
				"Балкон с панорамным видом",
			},
			InteriorImages: generateRoomImages("3", 5, 1),
		},
		{
			ID:          "4",
			Name:        "Сьют 4",
			Description: "Элегантный двухкомнатный номер с гостиной и спальней.",
			Price:       "7 500 ₽/ночь",
			MainImage:   "/static/images/rooms/4/4-1.webp",
			Capacity:    "3 гостя",
			Area:        "60 м²",
			BedType:     "Двуспальная кровать + диван",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Два телевизора",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция",
				"Сейф",
				"Ванная комната",
				"Фен",
				"Халаты и тапочки",
				"Гостиная зона",
			},
			InteriorImages: generateRoomImages("4", 13, 1),
		},
		{
			ID:          "5",
			Name:        "Сьют 5",
			Description: "Современный номер с дизайнерским интерьером.",
			Price:       "5 500 ₽/ночь",
			MainImage:   "/static/images/rooms/5/5-1.webp",
			Capacity:    "2 гостя",
			Area:        "40 м²",
			BedType:     "Двуспальная кровать",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Телевизор",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция",
				"Сейф",
				"Ванная комната",
				"Фен",
			},
			InteriorImages: generateRoomImages("5", 2, 1),
		},
		{
			ID:          "6",
			Name:        "Сьют 6",
			Description: "Уютный номер с прекрасным видом.",
			Price:       "5 800 ₽/ночь",
			MainImage:   "/static/images/rooms/6/6-1.webp",
			Capacity:    "2 гостя",
			Area:        "42 м²",
			BedType:     "Двуспальная кровать",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Телевизор",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция",
				"Сейф",
				"Ванная комната",
				"Фен",
			},
			InteriorImages: generateRoomImages("6", 4, 1),
		},
		{
			ID:          "7",
			Name:        "Сьют 7",
			Description: "Номер с дополнительными удобствами.",
			Price:       "6 200 ₽/ночь",
			MainImage:   "/static/images/rooms/7/7-1.webp",
			Capacity:    "2 гостя",
			Area:        "45 м²",
			BedType:     "Двуспальная кровать",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Телевизор",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция",
				"Сейф",
				"Ванная комната",
				"Фен",
			},
			InteriorImages: generateRoomImages("7", 2, 1),
		},
		{
			ID:          "8",
			Name:        "Сьют 8",
			Description: "Просторный номер с гостиной зоной.",
			Price:       "7 800 ₽/ночь",
			MainImage:   "/static/images/rooms/8/8-1.webp",
			Capacity:    "3 гостя",
			Area:        "55 м²",
			BedType:     "Двуспальная кровать + диван",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Два телевизора",
				"Кондиционер",
				"Мини-бар",
				"Чайная станция",
				"Сейф",
				"Ванная комната",
				"Фен",
				"Гостиная зона",
			},
			InteriorImages: generateRoomImages("8", 9, 1),
		},
		{
			ID:          "9",
			Name:        "Сьют 9",
			Description: "Президентский номер с эксклюзивным дизайном.",
			Price:       "12 000 ₽/ночь",
			MainImage:   "/static/images/rooms/9/9-1.webp",
			Capacity:    "4 гостя",
			Area:        "80 м²",
			BedType:     "Королевская кровать + два дивана",
			Features: []string{
				"Бесплатный Wi-Fi",
				"Три телевизора",
				"Кондиционер",
				"Мини-бар премиум",
				"Чайная станция с кофеваркой",
				"Сейф",
				"Джакузи",
				"Сауна",
				"Отдельная душевая кабина",
				"Фен",
				"Халаты и тапочки",
				"Большая гостиная",
				"Столовая зона",
				"Балкон с панорамным видом",
			},
			InteriorImages: generateRoomImages("9", 3, 1),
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
			Name:        "Бесплатный Wi-Fi",
			Description: "Высокоскоростной интернет на всей территории отеля",
			Icon:        "📶",
		},
		{
			Name:        "Парковка",
			Description: "Бесплатная охраняемая парковка для гостей отеля",
			Icon:        "🅿️",
		},
		{
			Name:        "Трансфер",
			Description: "Организация трансфера от/до аэропорта и ж/д вокзала",
			Icon:        "🚗",
		},
		{
			Name:        "Завтрак",
			Description: "Включен в стоимость проживания. Шведский стол с 7:00 до 10:00",
			Icon:        "🍳",
		},
		{
			Name:        "Круглосуточная стойка регистрации",
			Description: "Администрация работает 24/7 для вашего комфорта",
			Icon:        "🕐",
		},
		{
			Name:        "Уборка номеров",
			Description: "Ежедневная уборка и смена белья",
			Icon:        "🧹",
		},
		{
			Name:        "Прачечная",
			Description: "Услуги стирки и глажки белья",
			Icon:        "🧺",
		},
		{
			Name:        "Кондиционер",
			Description: "Во всех номерах установлены индивидуальные кондиционеры",
			Icon:        "❄️",
		},
		{
			Name:        "Сейф",
			Description: "Индивидуальные сейфы в каждом номере",
			Icon:        "🔒",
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
