package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/joho/godotenv"
)

type Usera struct {
	gorm.Model
	NAME     string
	LOGIN    string `gorm:"column:login"`
	PASSWORD string
	STATUS   string
	FRENDS   []string `gorm:"type:text[]"`
}
var dsn string

var lockUser Usera
var startuser bool = false

func Createdb(name string, user string, pass string, status string) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&Usera{})
	newUser := Usera{
		NAME:     name,
		LOGIN:     user,
		PASSWORD: pass,
		STATUS:   status,
		FRENDS:   []string{},
	}

	db.Create(&newUser)
	lockUser = newUser
	startuser = true
	fmt.Printf("\n✨ Создан %s! ВНИМАНИЕ, ваш логин для входа: %s\n", status, user)
}

func Clear() {
	if lockUser.STATUS != "админ" {
		fmt.Println("🚫 У вас нет прав для удаления БД")
		return
	}
	db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	db.Migrator().DropTable(&Usera{})
	db.AutoMigrate(&Usera{})
	fmt.Println("🧹 База данных полностью очищена")
}

func Checkdb() {
	if !startuser {
		fmt.Println("🔑 Сначала нужно авторизоваться!")
		return
	}
	db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	var list []Usera
	db.Find(&list)
	fmt.Printf("\n--- СПИСОК ПОЛЬЗОВАТЕЛЕЙ (%d) ---", len(list))
	for _, val := range list {
		fmt.Printf("\n[ID: %d] Имя: %s | Логин: %s | Статус: %s | Друзья: %v | пароль: %s", val.ID, val.NAME, val.LOGIN, val.STATUS, val.FRENDS, val.PASSWORD)
	}
	fmt.Println("\n--------------------------------")
}

func ConectUser(userInput string, pass string) {
	db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	lockUser = Usera{}

	userInput = strings.TrimSpace(strings.ToLower(userInput))
	pass = strings.TrimSpace(strings.ToLower(pass))

	// --- ВОТ ЭТОТ БЛОК ПОКАЖЕТ ПРАВДУ --
	result := db.Where("login = ? AND password = ?", userInput, pass).First(&lockUser)

	if result.Error == nil {
		startuser = true
		fmt.Printf("✅ Успешно! Вы вошли как: %s\n", lockUser.NAME)
	} else {
		fmt.Println("❌ Ошибка: пользователь не найден.")
	}
}

func AddFrends(targetLogin string) {
    db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    
    // 1. Находим того, кого добавляем
    var target Usera
    if err := db.Where("login = ?", targetLogin).First(&target).Error; err != nil {
        fmt.Println("❌ Такого пользователя нет")
        return
    }

    // 2. Обновляем массив в БД у текущего юзера
    // Используем append прямо в SQL, чтобы не таскать лишние данные
    db.Model(&lockUser).Update("frends", gorm.Expr("array_append(frends, ?)", targetLogin))
    
    fmt.Printf("✅ %s теперь в друзьях!\n", target.NAME)
}

func init() {
    // 1. Загружаем файл
    err := godotenv.Load()
    if err != nil {
        fmt.Println("Файл .env не найден!")
    }
    // 2. Присваиваем ГЛОБАЛЬНОЙ переменной dsn значение
    // Убедись, что ты НЕ используешь здесь := (это создаст локальную переменную)
    // Нужно использовать просто =
    dsn = os.Getenv("DB_DSN") 
}


func main() {
	m := bufio.NewScanner(os.Stdin)
	fmt.Println("🤖 Система авторизации готова. Команды: создать, создать админа, conect, посмотреть, clear, выйти")

	for {
		fmt.Print("\n> ")
		if !m.Scan() {
			break
		}
		cmd := strings.ToLower(strings.TrimSpace(m.Text()))

		switch cmd {
		case "создать", "создать аккаунт":
			fmt.Print("Имя: ")
			m.Scan() // Вместо обычного TrimSpace
			name := strings.TrimRight(m.Text(), "\r\n")
			fmt.Print("Пароль: ")
			m.Scan()
			pass := strings.ToLower(strings.TrimSpace(m.Text()))
			login := fmt.Sprintf("user_%d", rand.Intn(10000))
			Createdb(name, login, pass, "пользователь")

		case "создать админа":
			fmt.Print("Имя админа: ")
			m.Scan()
			name := strings.ToLower(strings.TrimSpace(m.Text()))
			fmt.Print("Пароль админа: ")
			m.Scan()
			pass := strings.ToLower(strings.TrimSpace(m.Text()))
			login := fmt.Sprintf("admin_%s_%d", name, rand.Intn(1000))
			Createdb(name, login, pass, "админ")

		case "посмотреть", "посмотреть бд":
			Checkdb()

		case "удалить", "удалить бд", "clear":
			Clear()

		case "подключится", "conect":
			fmt.Print("Логин (user_...): ")
			m.Scan()
			user := strings.ToLower(strings.TrimSpace(m.Text()))
			fmt.Print("Пароль: ")
			m.Scan()
			pass := strings.ToLower(strings.TrimSpace(m.Text()))
			ConectUser(user, pass)

		case "выйти из профиля":
			lockUser = Usera{}
			startuser = false
			fmt.Println("👋 Вы вышли из профиля")

		case "выйти":
			fmt.Println("Завершение работы...")
			return

		case "добавить друга": 
			fmt.Print("Логин (user_...): ")
			m.Scan()
			user := strings.ToLower(strings.TrimSpace(m.Text()))
			AddFrends(user)
		}
		
	}
}

