package main

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	_ "github.com/denisenkom/go-mssqldb"
	"github.com/jmoiron/sqlx"
	"github.com/samber/lo"
	"log"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

var db *sqlx.DB

type Users struct {
	Id_User      int    `db:"Id_User"`
	Email        string `db:"Email"`
	PasswordHash string `db:"PasswordHash"`
}

type Human struct {
	Id_Human int           `db:"Id_Human"`
	Name     string        `db:"Name"`
	Sex      string        `db:"Sex"`
	Level    float32       `db:"Level"`
	Id_User  sql.NullInt32 `db:"Id_User"`
}

type Cat struct {
	Id_Cat     int           `db:"Id_Cat"`
	Name       string        `db:"Name"`
	Sex        string        `db:"Sex"`
	Colour     string        `db:"Colour"`
	Age        int           `db:"Age"`
	Health     float32       `db:"Health"`
	Level      float32       `db:"Level"`
	Id_Weapon  sql.NullInt32 `db:"Id_Weapon"`
	Id_Clothes sql.NullInt32 `db:"Id_Clothes"`
}

type Clothes struct {
	Id_Clothes       int     `db:"Id_Clothes"`
	Name             string  `db:"Name"`
	Level            float32 `db:"Level"`
	Protection_level float32 `db:"Protection level"`
}

type Weapon struct {
	Id_Weapon int     `db:"Id_Weapon"`
	Name      string  `db:"Name"`
	Damage    float32 `db:"Damage"`
	Level     float32 `db:"Level"`
}

type Abilities struct {
	Id_Abilities int     `db:"Id_Abilities"`
	Name         string  `db:"Name"`
	Damage       float32 `db:"Damage"`
	Level        float32 `db:"Level"`
}

type CatFull struct {
	Id_Cat          int             `db:"Id_Cat"`
	Name            string          `db:"Name"`
	Sex             string          `db:"Sex"`
	Colour          string          `db:"Colour"`
	Age             int             `db:"Age"`
	Health          float32         `db:"Health"`
	Level           float32         `db:"Level"`
	ClothesName     sql.NullString  `db:"Clothes Name"`
	ClothesLevel    sql.NullFloat64 `db:"Clothes Level"`
	ProtectionLevel sql.NullFloat64 `db:"Protection Level"`
	WeaponName      sql.NullString  `db:"Weapon Name"`
	WeaponDamage    sql.NullFloat64 `db:"Weapon Damage"`
	WeaponLevel     sql.NullFloat64 `db:"Weapon Level"`
	AbilitiesList   sql.NullString  `db:"Abilities List"`
}

type Clothes_in_Inventory struct {
	id_CInv      int `db:"id_CInv"`
	id_Inventory int `db:"id_Inventory"`
	id_Clothes   int `db:"id_Clothes"`
}

type Weapon_in_Inventory struct {
	id_WInv      int `db:"id_WInv"`
	id_Inventory int `db:"id_Inventory"`
	id_Weapon    int `db:"id_Weapon"`
}

type Humans_cat struct {
	id_HumCat int `db:"id_HumCat"`
	id_Human  int `db:"id_Human"`
	id_Cat    int `db:"id_Cat"`
}

type Abillities_cat struct {
	id_Abcat     int `db:"id_Abcat"`
	id_Cat       int `db:"id_Cat"`
	id_Abilities int `db:"id_Abilities"`
}

func main() {
	// Подключение к базе данных SQL Server
	var err error
	db, err = sqlx.Open("sqlserver", "server=localhost;database=DB_KW;trusted_connection=yes")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		panic("Не удалось подключиться к базе данных: " + err.Error())
	}

	// Настройка интерфейса
	Application := app.New()
	MyWindow := Application.NewWindow("Game DataBase")
	MyWindow.Resize(fyne.NewSize(720, 480))
	AddMenu(MyWindow)
	MyWindow.Show()
	MyWindow.SetMaster()
	Application.Run()
}

func AddMenu(window fyne.Window) {

	quit := fyne.NewMenuItem("Выход", nil)
	quit.IsQuit = true
	file := fyne.NewMenu("Файл", quit)

	// Просмотр
	It_users := fyne.NewMenuItem("Пользователей", func() { ViewDB(window, "User") })
	It_Humans := fyne.NewMenuItem("Персонажей", func() { ViewDB(window, "Human") })
	It_Cats := fyne.NewMenuItem("Котов", func() { ViewDB(window, "Cat") })
	It_CatsFull := fyne.NewMenuItem("Котов со способностями", func() { ViewDB(window, "CatFull") })
	It_Clothes := fyne.NewMenuItem("Одежды", func() { ViewDB(window, "Clothes") })
	It_Weapon := fyne.NewMenuItem("Оружия", func() { ViewDB(window, "Weapon") })
	It_Abilities := fyne.NewMenuItem("Способностей", func() { ViewDB(window, "Abilities") })
	view := fyne.NewMenu("Просмотр", It_users, It_Humans, It_Cats, It_CatsFull, It_Clothes, It_Weapon, It_Abilities)

	Cat_Abilities := fyne.NewMenuItem("Добавить способности", func() { AbilForCat(window) })

	//  Функции Войти в систему и посмотреть таблицы для пользователя. Добаивть ему оружие или животных
	Login := fyne.NewMenuItem("Войти", func() {
		result := make(chan Users)
		go func() {
			entranceDialog(window, result)
			user := <-result
			if user.Id_User > 0 {
				fmt.Println("Успешный вход:", user)
				entrance(window, user)
			} else {
				fmt.Println("Вход отменен или неудачен.")
			}
		}()
	})
	Registration := fyne.NewMenuItem("Регистрация", func() { registrationW(window) })
	for_User := fyne.NewMenu("Функционал", Cat_Abilities, Login, Registration)

	// О программе
	about := fyne.NewMenuItem("О программе", func() {
		inf := dialog.NewInformation("О программе", "Версия 1.10\n\nН.\n", window)
		inf.Resize(fyne.NewSize(250, 20))
		inf.Show()
	})
	help := fyne.NewMenu("Помощь", about)

	// Меню
	MyMenu := fyne.NewMainMenu(
		file,
		view,
		for_User,
		help,
	)
	window.SetMainMenu(MyMenu)
}

func getDataFromDB(query string, result interface{}) error {
	err := db.Select(result, query)
	if err != nil {
		return err
	}
	return nil
}

func AbilForCat(window fyne.Window) {
	query := "EXEC getCat"
	var catRows []CatFull
	err := getDataFromDB(query, &catRows)
	if err != nil {
		dialog.NewError(fmt.Errorf("Ошибка при получении котов: %v", err), window).Show()
		return
	}

	filteredItems := catRows
	var searchCat *widget.Entry
	var UpdateButton *widget.Button
	AbilTab := container.NewAppTabs()

	// Создаем список котов
	catList := widget.NewList(
		func() int {
			return len(filteredItems)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("")
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText(fmt.Sprintf("id=%d, Имя: %v", filteredItems[id].Id_Cat, filteredItems[id].Name)) // Показываем id, имя кота
		},
	)

	// Переменная для выбранного кота
	var selectedCat *CatFull

	// Контейнер для списка котов с прокруткой
	scrollContainer := container.NewScroll(catList)
	scrollContainer.Resize(fyne.NewSize(200, 250))

	// Popup для отображения списка котов
	popup := widget.NewPopUp(scrollContainer, window.Canvas())
	popup.Hide()
	popup.Resize(fyne.NewSize(200, 250))

	// Обработчик выбора кота из списка
	catList.OnSelected = func(id widget.ListItemID) {
		selectedCat = &filteredItems[id]
		searchCat.SetText(selectedCat.Name)
		popup.Hide()

		// Обновляем вкладки AppTabs для выбранного кота
		ad := container.NewTabItem("Удалить", delTable(window, "Abilities", selectedCat.Id_Cat))
		de := container.NewTabItem("Добавить", addTable(window, "GetAbilities", selectedCat.Id_Cat))
		UpdateButton.Enable()
		AbilTab.Items = []*container.TabItem{ad, de} // Заменяем вкладки
		AbilTab.Refresh()
	}

	searchCat = widget.NewEntry()
	searchCat.SetPlaceHolder("Поиск по имени кота")

	searchButton := widget.NewButton("Поиск", func() {
		// Фильтрация списка котов по имени
		filteredItems = nil
		for _, item := range catRows {
			if strings.Contains(strings.ToLower(item.Name), strings.ToLower(searchCat.Text)) {
				filteredItems = append(filteredItems, item)
			}
		}
		catList.Refresh()
		if len(filteredItems) > 0 {
			popup.Show()
		} else {
			popup.Hide()
		}
	})

	UpdateButton = widget.NewButton("Обновить", func() {
		// Обновляем вкладки AppTabs для выбранного кота
		ad := container.NewTabItem("Удалить", delTable(window, "Abilities", selectedCat.Id_Cat))
		de := container.NewTabItem("Добавить", addTable(window, "GetAbilities", selectedCat.Id_Cat))
		AbilTab.Items = []*container.TabItem{ad, de} // Заменяем вкладки
		AbilTab.Refresh()
	})
	UpdateButton.Disable()

	// Контейнер для кнопки и поля поиска
	searchContainer := container.NewBorder(nil, nil, nil, searchButton, searchCat)

	content := container.NewBorder(searchContainer, UpdateButton, nil, nil, AbilTab)
	window.SetContent(content)
}

func getDataForDelAdd(q string, id int) interface{} {
	var query string
	var data interface{}

	switch q {
	case "Clothes":
		query = fmt.Sprintf("SELECT Clothes.Id_Clothes, Clothes.Name, Clothes.Level, Clothes.Protection_level As 'Protection level' FROM Human "+
			"JOIN Inventory ON Human.id_User = %d "+
			"JOIN Clothes_in_Inventory ON Inventory.id_Inventory = Clothes_in_Inventory.id_Inventory "+
			"JOIN Clothes ON Clothes_in_Inventory.id_Clothes = Clothes.id_Clothes ", id)
		var clothesRows []Clothes
		data = &clothesRows
	case "Weapon":
		query = fmt.Sprintf("SELECT Weapon.Id_Weapon, Weapon.Name, Weapon.Damage, Weapon.Level FROM Human "+
			"JOIN Inventory ON Human.id_User = %d "+
			"JOIN Weapon_in_Inventory ON Inventory.id_Inventory = Weapon_in_Inventory.id_Inventory "+
			"JOIN Weapon ON Weapon_in_Inventory.id_Weapon = Weapon.id_Weapon", id)
		var weaponRows []Weapon
		data = &weaponRows
	case "Cat":
		query = fmt.Sprintf("EXEC GetCat %d", id)
		var CatRows []CatFull
		data = &CatRows
	case "Abilities":
		query = fmt.Sprintf("SELECT Abilities.Id_Abilities, Abilities.Name, Abilities.Damage, Abilities.Level FROM Abilities_cat "+
			"JOIN Abilities ON Abilities_cat.id_Abilities = Abilities.id_Abilities "+
			"WHERE Abilities_cat.id_Cat = %d", id)
		var AbilitiesRows []Abilities
		data = &AbilitiesRows
	case "GetWeapon":
		query = fmt.Sprintf("EXEC getWeapon")
		var weaponRows []Weapon
		data = &weaponRows
	case "GetClothes":
		query = fmt.Sprintf("EXEC getClothes")
		var clothesRows []Clothes
		data = &clothesRows
	case "GetCat":
		query = fmt.Sprintf("EXEC getCat")
		var catRows []CatFull
		data = &catRows
	case "GetAbilities":
		query = fmt.Sprintf("EXEC GetAbilities")
		var AbilitiesRows []Abilities
		data = &AbilitiesRows
	default:
		log.Fatal("Неизвестная таблица: ", q)
	}

	err := getDataFromDB(query, data)
	if err != nil {
		log.Fatal("Ошибка при выполнении запроса: ", err)
	}

	return data
}

func delTable(window fyne.Window, q string, id int) fyne.CanvasObject {
	data := getDataForDelAdd(q, id)

	fmt.Printf("Данные из : %+v\n", data)
	fmt.Println(reflect.ValueOf(data))

	dataType := reflect.TypeOf(data)
	dataValue := reflect.ValueOf(data)

	if dataType.Kind() == reflect.Ptr {
		dataType = dataType.Elem() // Из указателя на тип получаем сам тип
		dataValue = dataValue.Elem()
	}

	if dataType.Kind() != reflect.Slice {
		log.Fatal("Ожидался срез данных", dataValue)
	}

	//Название столбцов и строки из БД
	var headers []string
	var rows [][]string

	for i := 0; i < dataValue.Len(); i++ {
		elem := dataValue.Index(i)

		var row []string
		for j := 0; j < elem.NumField(); j++ {
			field := elem.Field(j)

			if i == 0 {
				headers = append(headers, dataType.Elem().Field(j).Name) // здесь Elem необходим, т.к у нас массив структур, а чтобы получить структуру, мы используем elem
			}

			value := field.Interface()
			// Обработка `sql.Null*` и указателей
			switch v := value.(type) {
			case sql.NullInt32:
				if v.Valid {
					row = append(row, fmt.Sprintf("%d", v.Int32))
				} else {
					row = append(row, "NULL")
				}
			case sql.NullFloat64:
				if v.Valid {
					row = append(row, fmt.Sprintf("%f", v.Float64))
				} else {
					row = append(row, "NULL")
				}
			case sql.NullString:
				if v.Valid {
					row = append(row, v.String)
				} else {
					row = append(row, "NULL")
				}
			case *int:
				if v != nil {
					row = append(row, fmt.Sprintf("%d", *v))
				} else {
					row = append(row, "NULL")
				}
			case *string:
				if v != nil {
					row = append(row, *v)
				} else {
					row = append(row, "NULL")
				}
			default:
				row = append(row, fmt.Sprintf("%v", value))
			}
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		for i := 0; i < dataType.Elem().NumField(); i++ {
			headers = append(headers, dataType.Elem().Field(i).Name)
		}
	}

	columnWidths := calculateColumnWidths(headers, rows)

	table := widget.NewTable(
		func() (int, int) { return len(rows) + 1, len(headers) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			return label
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 && id.Col >= 0 { // Верхняя строка заголовков
				label.SetText(headers[id.Col])
			} else if id.Col == 0 && id.Row > 0 { // Левая колонка с метками
				label.SetText(rows[id.Row-1][0])

			} else if id.Row > 0 && id.Col > 0 { // Остальные ячейки
				label.SetText(rows[id.Row-1][id.Col])
			}
		},
	)

	var selectedRow int = -1 // Хранит индекс выбранной строки
	// Обработчик выбора строки
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row > 0 { // Игнорируем заголовок
			selectedRow = id.Row - 1 // Сохраняем индекс выбранной строки
		} else {
			selectedRow = -1 // если заголовок
		}
	}

	// Установка ширины каждого столбца
	for col, width := range columnWidths {
		table.SetColumnWidth(col, width)
	}
	deleteId := make([]string, 0) //массив удаленных строк

	// Кнопки
	deleteButton := widget.NewButton("Удалить", func() {
		if selectedRow >= 0 && selectedRow < len(rows) {
			if len(rows[selectedRow]) > 0 && rows[selectedRow][0] != "" {
				deleteId = append(deleteId, rows[selectedRow][0])
			}
			rows = append(rows[:selectedRow], rows[selectedRow+1:]...) // Удаляем строку
			table.Refresh()
			selectedRow = -1
		}
		table.UnselectAll()
	})

	saveButton := widget.NewButton("Сохранить", func() {
		// Обработка изменений
		DelChanges(deleteId, q, window)
		deleteId = make([]string, 0)
	})
	// Оборачивание таблицы в скроллируемый контейнер
	scrollableTable := container.NewScroll(table)
	scrollableTable.SetMinSize(fyne.NewSize(700, 400)) // Размер области для таблицы

	return container.NewBorder(nil, container.NewHBox(deleteButton, saveButton), nil, nil, scrollableTable)
}

func DelChanges(delId []string, q string, window fyne.Window) {
	var query string
	var err error

	switch q {
	case "Clothes":
		query = fmt.Sprintf("DELETE TOP (1) FROM Clothes_in_Inventory  WHERE Id_Clothes = @id")
	case "Weapon":

		query = fmt.Sprintf("DELETE TOP (1) FROM Weapon_in_Inventory WHERE Id_Weapon = @id")
	case "Cat":

		query = fmt.Sprintf("DELETE FROM Humans_cat WHERE Id_Cat = @id")
	case "Abilities":
		query = fmt.Sprintf("DELETE TOP (1) FROM Abilities_Cat WHERE Id_Abilities = @id")
	default:
		log.Fatal("Неизвестная таблица: ", q)
	}

	for _, id := range delId {
		fmt.Println(":     ---  ", query, id)
		_, err = db.Exec(query, sql.Named("id", id))
		if err != nil {
			errWindow := dialog.NewError(fmt.Errorf("Ошибка при выполнении INSERT: %v", err), window)
			errWindow.Resize(fyne.NewSize(250, 20))
			errWindow.Show()

		}
	}

}

func addTable(window fyne.Window, q string, id int) fyne.CanvasObject {
	data := getDataForDelAdd(q, id)

	fmt.Printf("Данные из : %+v\n", data)
	fmt.Println(reflect.ValueOf(data))

	dataType := reflect.TypeOf(data)
	dataValue := reflect.ValueOf(data)

	if dataType.Kind() == reflect.Ptr {
		dataType = dataType.Elem() // Из указателя на тип получаем сам тип
		dataValue = dataValue.Elem()
	}

	if dataType.Kind() != reflect.Slice {
		log.Fatal("Ожидался срез данных", dataValue)
	}

	//Название столбцов и строки из БД
	var headers []string
	var rows [][]string

	for i := 0; i < dataValue.Len(); i++ {
		elem := dataValue.Index(i)

		var row []string
		for j := 0; j < elem.NumField(); j++ {
			field := elem.Field(j)

			if i == 0 {
				headers = append(headers, dataType.Elem().Field(j).Name) // здесь Elem необходим, т.к у нас массив структур, а чтобы получить структуру, мы используем elem
			}

			value := field.Interface()
			// Обработка `sql.Null*` и указателей
			switch v := value.(type) {
			case sql.NullInt32:
				if v.Valid {
					row = append(row, fmt.Sprintf("%d", v.Int32))
				} else {
					row = append(row, "NULL")
				}
			case sql.NullFloat64:
				if v.Valid {
					row = append(row, fmt.Sprintf("%f", v.Float64))
				} else {
					row = append(row, "NULL")
				}
			case sql.NullString:
				if v.Valid {
					row = append(row, v.String)
				} else {
					row = append(row, "NULL")
				}
			case *int:
				if v != nil {
					row = append(row, fmt.Sprintf("%d", *v))
				} else {
					row = append(row, "NULL")
				}
			case *string:
				if v != nil {
					row = append(row, *v)
				} else {
					row = append(row, "NULL")
				}
			default:
				row = append(row, fmt.Sprintf("%v", value))
			}
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		for i := 0; i < dataType.Elem().NumField(); i++ {
			headers = append(headers, dataType.Elem().Field(i).Name)
		}
	}

	columnWidths := calculateColumnWidths(headers, rows)

	table := widget.NewTable(
		func() (int, int) { return len(rows) + 1, len(headers) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			return label
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			label := obj.(*widget.Label)

			if id.Row == 0 && id.Col >= 0 { // Верхняя строка заголовков
				label.SetText(headers[id.Col])
			} else if id.Col == 0 && id.Row > 0 { // Левая колонка с метками
				label.SetText(rows[id.Row-1][0])

			} else if id.Row > 0 && id.Col > 0 { // Остальные ячейки
				label.SetText(rows[id.Row-1][id.Col])
			}
		},
	)

	var selectedRow int = -1 // Хранит индекс выбранной строки
	// Обработчик выбора строки
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row > 0 { // Игнорируем заголовок
			selectedRow = id.Row - 1 // Сохраняем индекс выбранной строки
		} else {
			selectedRow = -1
		}
	}

	// Установка ширины каждого столбца
	for col, width := range columnWidths {
		table.SetColumnWidth(col, width)
	}

	addId := make([]string, 0) //массив удаленных строк

	// Кнопки
	addButton := widget.NewButton("Добавить", func() {
		if selectedRow >= 0 && selectedRow < len(rows) {
			if len(rows[selectedRow]) > 0 && rows[selectedRow][0] != "" {
				addId = append(addId, rows[selectedRow][0])
			}
			selectedRow = -1 // Сбрасываем выбор
		}
		table.UnselectAll()
	})

	saveButton := widget.NewButton("Сохранить", func() {
		// Обработка изменений
		addChanges(id, addId, q, window)
		addId = make([]string, 0)
	})
	// Оборачивание таблицы в скроллируемый контейнер
	scrollableTable := container.NewScroll(table)
	scrollableTable.SetMinSize(fyne.NewSize(700, 400))

	return container.NewBorder(nil, container.NewHBox(addButton, saveButton), nil, nil, scrollableTable)

}

func addChanges(id_User int, addId []string, q string, window fyne.Window) {
	var query string
	var id_w int
	var err error

	switch q {
	case "GetClothes":
		query = fmt.Sprintf("INSERT INTO Clothes_in_Inventory VALUES (@id_w, @id)")
		err = db.QueryRow("SELECT id_Inventory FROM Human "+
			"JOIN Inventory ON Human.id_Human = Inventory.id_Human "+
			"WHERE Human.id_User = @id", sql.Named("id", id_User)).Scan(&id_w)
	case "GetWeapon":
		query = fmt.Sprintf("INSERT INTO Weapon_in_Inventory VALUES (@id_w, @id)")
		err = db.QueryRow("SELECT id_Inventory FROM Human "+
			"JOIN Inventory ON Human.id_Human = Inventory.id_Human "+
			"WHERE Human.id_User = @id", sql.Named("id", id_User)).Scan(&id_w)
	case "GetCat":
		query = fmt.Sprintf("INSERT INTO Humans_cat VALUES (@id_w, @id)")
		err = db.QueryRow("SELECT id_Human FROM Human "+
			"WHERE Human.id_User = @id", sql.Named("id", id_User)).Scan(&id_w)
	case "GetAbilities":
		query = fmt.Sprintf("INSERT INTO Abilities_cat VALUES (@id_w, @id)")
		id_w = id_User
	default:
		log.Fatal("Неизвестная таблица: ", q)
	}

	if err != nil {
		errWindow := dialog.NewError(fmt.Errorf("Ошибка получения "+q, err), window)
		errWindow.Resize(fyne.NewSize(250, 20))
		errWindow.Show()
		return
	}

	for _, id := range addId {
		fmt.Println(":     ---  ", query, id_w, id)
		_, err = db.Exec(query, sql.Named("id_w", id_w), sql.Named("id", id))
		if err != nil {
			errWindow := dialog.NewError(fmt.Errorf("Ошибка при выполнении INSERT: %v", err), window)
			errWindow.Resize(fyne.NewSize(250, 20))
			errWindow.Show()
		}
	}

}
func entrance(window fyne.Window, user Users) {
	fmt.Println(user)

	labelLog := widget.NewLabelWithStyle(
		"Пользователь: "+user.Email,
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)
	exitButton := widget.NewButton("Выйти", func() { window.SetContent(container.NewVBox()) })

	// Функция для создания вкладок
	createTabs := func() *container.AppTabs {
		tCl := container.NewAppTabs(
			container.NewTabItem("Удалить", delTable(window, "Clothes", user.Id_User)),
			container.NewTabItem("Добавить", addTable(window, "GetClothes", user.Id_User)),
		)
		tWe := container.NewAppTabs(
			container.NewTabItem("Удалить", delTable(window, "Weapon", user.Id_User)),
			container.NewTabItem("Добавить", addTable(window, "GetWeapon", user.Id_User)),
		)
		tCa := container.NewAppTabs(
			container.NewTabItem("Удалить", delTable(window, "Cat", user.Id_User)),
			container.NewTabItem("Добавить", addTable(window, "GetCat", user.Id_User)),
		)

		tCl.SetTabLocation(container.TabLocationLeading)
		tWe.SetTabLocation(container.TabLocationLeading)
		tCa.SetTabLocation(container.TabLocationLeading)

		tab := container.NewAppTabs(
			container.NewTabItem("Одежда", tCl),
			container.NewTabItem("Оружие", tWe),
			container.NewTabItem("Питомцы", tCa),
		)

		return tab
	}

	// Создание начальных вкладок
	tab := createTabs()

	var updateButton *widget.Button

	updateButton = widget.NewButton("Обновить", func() {
		newTab := createTabs()
		window.SetContent(createContent(newTab, labelLog, exitButton, updateButton))
	})

	buttons := container.NewHBox(
		labelLog,
		exitButton,
		updateButton,
	)

	content := container.NewBorder(
		container.NewVBox(
			widget.NewSeparator(),
			buttons,
			widget.NewSeparator(),
		), // Верхняя часть
		nil, // Нижняя часть
		nil, // Левая часть
		nil, // Правая часть
		tab, // Центральная часть, которая растягивается
	)

	window.SetContent(content)
}

func createContent(tab *container.AppTabs, labelLog *widget.Label, exitButton *widget.Button, updateButton *widget.Button) *fyne.Container {
	buttons := container.NewHBox(
		labelLog,
		exitButton,
		updateButton,
	)

	return container.NewBorder(
		container.NewVBox(
			widget.NewSeparator(),
			buttons,
			widget.NewSeparator(),
		),
		nil,
		nil,
		nil,
		tab,
	)
}

func entranceDialog(parent fyne.Window, result chan Users) {
	var Reg *dialog.CustomDialog

	labelLog := widget.NewLabelWithStyle(
		"Введите логин:",
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)
	labelPass := widget.NewLabelWithStyle(
		"Введите пароль:",
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)

	// Поля ввода
	loginEntry := widget.NewEntry()
	passwordEntry := widget.NewPasswordEntry()
	loginEntry.SetText("nik")
	passwordEntry.SetText("1234")

	// Кнопки
	submitButton := widget.NewButton("Войти", func() {
		err, user := entranceCheck(loginEntry.Text, passwordEntry.Text)
		if err != nil {
			dialog.ShowInformation("Ошибка", fmt.Sprintf("%v", err), parent)
		} else {
			Reg.Hide()
			Reg = nil
			result <- *user // Отправляем результат в канал
		}
	})
	cancelButton := widget.NewButton("Отмена", func() {
		Reg.Hide()
		Reg = nil
		result <- Users{} // Отправляем пустую структуру, если вход отменен
	})

	// Контейнер для кнопок
	buttons := container.NewHBox(
		layout.NewSpacer(),
		submitButton,
		cancelButton,
		layout.NewSpacer(),
	)

	// Содержимое диалога
	content := container.NewVBox(
		widget.NewSeparator(),
		labelLog,
		loginEntry,
		labelPass,
		passwordEntry,
		widget.NewSeparator(),
		buttons,
	)

	// Создание и показ модального диалога
	Reg = dialog.NewCustomWithoutButtons("Вход", content, parent)
	Reg.Resize(fyne.NewSize(400, 250))
	Reg.Show()
}

func entranceCheck(Login string, password string) (error, *Users) {
	var existingUser []Users

	query := "EXECUTE GetUser @Email"
	err := db.Select(&existingUser, query, sql.Named("Email", Login))

	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("ошибка при проверке существующего пользователя: %v", err), nil
	}

	if len(existingUser) == 0 {
		return fmt.Errorf("пользователь с таким Email не существует"), nil
	}

	pasHash, err := hashPassword(password)
	if err != nil {
		return fmt.Errorf("ошибка при хешировании пароля: %v", err), nil
	}

	if pasHash != existingUser[0].PasswordHash {
		return fmt.Errorf("Неверный пароль"), nil
	}

	return nil, &existingUser[0]
}

func hashPassword(password string) (string, error) {
	hash := sha256.New()
	hash.Write([]byte(password))
	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func addUser(Login string, password string, passwordRep string) error {

	if password != passwordRep {
		return fmt.Errorf("пароли не совпадают")
	}
	if len(password) < 4 {
		return fmt.Errorf("длина пароля менее 4 символов")
	}

	var existingUser []string

	// Запрос к БД
	query := "SELECT Email FROM Users WHERE Email = @Email"
	err := db.Select(&existingUser, query, sql.Named("Email", Login))
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("ошибка при проверке существующего пользователя: %v", err)
	}

	// Найден ли существующий пользователь
	if len(existingUser) != 0 {
		return fmt.Errorf("пользователь с таким Email уже существует")
	}

	// Генерация хэша пароля
	passwordHash, err := hashPassword(password) // функция для хэширования пароля
	if err != nil {
		return fmt.Errorf("ошибка при хэшировании пароля: %v", err)
	}

	// Добавляем нового пользователя
	insertQuery := "INSERT INTO Users (Email, PasswordHash) VALUES (@Email, @PassHash)"
	_, err = db.Exec(insertQuery, sql.Named("Email", Login), sql.Named("PassHash", passwordHash))
	if err != nil {
		return fmt.Errorf("ошибка при добавлении пользователя: %v", err)
	}

	return nil
}

func registrationW(parent fyne.Window) {
	var Reg *dialog.CustomDialog

	labelLog := widget.NewLabelWithStyle(
		"Создайте логин:",
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)
	labelPass := widget.NewLabelWithStyle(
		"Придумайте пароль:",
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)
	labelPassRep := widget.NewLabelWithStyle(
		"Повторите пароль:",
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)

	// Поля ввода
	loginEntry := widget.NewEntry()
	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Не менее 4 символов")
	passwordRepEntry := widget.NewPasswordEntry()
	passwordRepEntry.SetPlaceHolder("Не менее 4 символов")

	// Кнопки
	submitButton := widget.NewButton("Зарегистрироваться", func() {
		err := addUser(loginEntry.Text, passwordEntry.Text, passwordRepEntry.Text)
		if err != nil {
			dialog.ShowInformation("Ошибка", fmt.Sprintf("%v", err), parent)
		} else {
			Reg.Hide()
			Reg = nil
			dialog.ShowInformation("Успех", "Вы зарегистрированы!", parent)
		}

	})
	cancelButton := widget.NewButton("Отмена", func() { Reg.Hide(); Reg = nil })

	// Контейнер для кнопок
	buttons := container.NewHBox(
		layout.NewSpacer(),
		submitButton,
		cancelButton,
		layout.NewSpacer(),
	)

	// Содержимое диалога
	content := container.NewVBox(

		widget.NewSeparator(),
		labelLog,
		loginEntry,
		labelPass,
		passwordEntry,
		labelPassRep,
		passwordRepEntry,
		widget.NewSeparator(),
		buttons,
	)

	// Создание и показ модального диалога
	Reg = dialog.NewCustomWithoutButtons("Регистрация", content, parent)
	Reg.Resize(fyne.NewSize(400, 250))
	Reg.Show()
}

// Вычисляет ширину каждого столбца
func calculateColumnWidths(headers []string, rows [][]string) []float32 {
	columnWidths := make([]float32, len(headers))

	for col := range headers {
		maxLen := utf8.RuneCountInString(headers[col])

		for _, row := range rows {
			cellLen := utf8.RuneCountInString(row[col])
			if cellLen > maxLen {
				maxLen = cellLen
			}
		}

		// Установка ширины с коэффициентом
		columnWidths[col] = float32(maxLen * 12) // 8 — приблизительная ширина символа в пикселях
	}
	return columnWidths
}

// Глубокая копия среза
func deepCopySlice(src [][]string) [][]string {
	dst := make([][]string, len(src))
	for i := range src {
		dst[i] = append([]string{}, src[i]...) // Копируем вложенный срез
	}
	return dst
}

func displayData(window fyne.Window, data interface{}) {
	fmt.Printf("Данные из : %+v\n", data)
	fmt.Println(reflect.ValueOf(data))

	dataType := reflect.TypeOf(data)
	dataValue := reflect.ValueOf(data)

	if dataType.Kind() == reflect.Ptr {
		dataType = dataType.Elem() // Из указателя на тип получаем сам тип
		dataValue = dataValue.Elem()
	}

	if dataType.Kind() != reflect.Slice {
		log.Fatal("Ожидался срез данных", dataValue)
		return
	}

	//Название столбцов и строки из БД
	var headers []string
	var rows [][]string

	for i := 0; i < dataValue.Len(); i++ {
		elem := dataValue.Index(i)

		var row []string
		for j := 0; j < elem.NumField(); j++ {
			field := elem.Field(j)

			if i == 0 {
				headers = append(headers, dataType.Elem().Field(j).Name) // здесь Elem необходим, т.к у нас массив структур, а чтобы получить структуру, мы используем elem
			}

			value := field.Interface()
			// Обработка `sql.Null*` и указателей
			switch v := value.(type) {
			case sql.NullInt32:
				if v.Valid {
					row = append(row, fmt.Sprintf("%d", v.Int32))
				} else {
					row = append(row, "NULL")
				}
			case sql.NullFloat64:
				if v.Valid {
					row = append(row, fmt.Sprintf("%f", v.Float64))
				} else {
					row = append(row, "NULL")
				}
			case sql.NullString:
				if v.Valid {
					row = append(row, v.String)
				} else {
					row = append(row, "NULL")
				}
			case *int:
				if v != nil {
					row = append(row, fmt.Sprintf("%d", *v))
				} else {
					row = append(row, "NULL")
				}
			case *string:
				if v != nil {
					row = append(row, *v)
				} else {
					row = append(row, "NULL")
				}
			default:
				row = append(row, fmt.Sprintf("%v", value))
			}
		}
		rows = append(rows, row)
	}

	if len(rows) == 0 {
		for i := 0; i < dataType.Elem().NumField(); i++ {
			headers = append(headers, dataType.Elem().Field(i).Name)
		}
	}

	columnWidths := calculateColumnWidths(headers, rows)

	// Карта для отслеживания изменений
	changedRows := make(map[int]map[string]string)
	withOutModifying := make([][]string, len(rows))
	copy(withOutModifying, rows)
	editing := false

	// Создаем таблицу для отображения данных
	table := widget.NewTable(
		func() (int, int) { return len(rows) + 1, len(headers) },
		func() fyne.CanvasObject {
			// Создаём контейнер с меткой и полем ввода
			label := widget.NewLabel("")
			entry := widget.NewEntry()
			entry.Hide() // Скрываем поле ввода по умолчанию
			return container.NewStack(label, entry)
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			container := obj.(*fyne.Container)
			label := container.Objects[0].(*widget.Label)
			entry := container.Objects[1].(*widget.Entry)

			if id.Row == 0 && id.Col >= 0 { // Верхняя строка заголовков
				label.SetText(headers[id.Col])
				entry.Hide()
				label.Show()
			} else if id.Col == 0 && id.Row > 0 { // Левая колонка с метками

				label.SetText(rows[id.Row-1][0])
				entry.Hide()
				label.Show()
			} else if id.Row > 0 && id.Col > 0 { // Остальные ячейки
				if editing &&
					!(dataType.Elem() == reflect.TypeOf(Users{}) && id.Col == 2) &&
					!(false) {

					rowIndex := id.Row - 1
					colIndex := id.Col

					label.Hide()
					entry.Show()
					entry.SetText(rows[id.Row-1][id.Col])

					// Фиксация изменений при редактировании
					entry.OnChanged = func(newValue string) {
						if _, ok := changedRows[rowIndex]; !ok {
							changedRows[rowIndex] = make(map[string]string)
							changedRows[rowIndex][headers[0]] = rows[rowIndex][0]
						}
						changedRows[rowIndex][headers[colIndex]] = newValue
						rows[rowIndex][colIndex] = newValue
					}
				} else {
					entry.Hide()
					label.Show()
					label.SetText(rows[id.Row-1][id.Col])
				}

			}
		},
	)

	var selectedRow int = -1 // Хранит индекс выбранной строки

	// Обработчик выбора строки
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row > 0 { // Игнорируем заголовок
			selectedRow = id.Row - 1 // Сохраняем индекс выбранной строки
		} else {
			selectedRow = -1
		}
	}

	// Установка ширины каждого столбца
	for col, width := range columnWidths {
		table.SetColumnWidth(col, width)
	}

	deleteId := make([]string, 0) //массив удаленных строк

	// Кнопки
	deleteButton := widget.NewButton("Удалить", func() {
		if selectedRow >= 0 && selectedRow < len(rows) {
			if len(rows[selectedRow]) > 0 && rows[selectedRow][0] != "" {
				deleteId = append(deleteId, rows[selectedRow][0])
			}
			rows = append(rows[:selectedRow], rows[selectedRow+1:]...) // Удаляем строку
			table.Refresh()
			selectedRow = -1
		}
		table.UnselectAll()
	})
	deleteButton.Disable()
	addButton := widget.NewButton("Добавить", func() {
		newRow := make([]string, len(headers))
		rows = append(rows, newRow)
		table.Refresh()
	})
	addButton.Disable()
	var saveButton *widget.Button
	saveButton = widget.NewButton("Сохранить", func() {
		fmt.Println("Измененные строки:", changedRows)

		// Обработка изменений
		processChanges(changedRows, rows, dataType.Elem(), headers, deleteId, window)

		// Сброс флага редактирования и карты изменений
		withOutModifying = deepCopySlice(rows)
		editing = false
		addButton.Disable()
		saveButton.Disable()
		deleteButton.Disable()
		changedRows = make(map[int]map[string]string)
		deleteId = make([]string, 0)

		// Установка ширины каждого столбца
		columnWidths := calculateColumnWidths(headers, rows)
		for col, width := range columnWidths {
			table.SetColumnWidth(col, width)
		}

		table.Refresh()
	})
	saveButton.Disable()

	editButton := widget.NewButton("Редактировать", func() {
		editing = !editing
		if editing {
			addButton.Enable()
			deleteButton.Enable()
			saveButton.Enable()
		} else {
			addButton.Disable()
			deleteButton.Disable()
			saveButton.Disable()
			rows = deepCopySlice(withOutModifying)
			changedRows = make(map[int]map[string]string)
			deleteId = make([]string, 0)
		}
		table.Refresh()
	})

	if dataType.Elem().Name() == "CatFull" {
		editButton.Disable()
		addButton.Disable()
		saveButton.Disable()
	}

	buttons := container.NewHBox(editButton, saveButton, addButton, deleteButton)

	scrollableTable := container.NewScroll(table)
	scrollableTable.SetMinSize(fyne.NewSize(700, 400)) // Размер области для таблицы

	window.SetContent(container.NewBorder(nil, buttons, nil, nil, scrollableTable))
}

func processChanges(changeRows map[int]map[string]string, oldRows [][]string, dataType reflect.Type, headers []string, deleteId []string, window fyne.Window) {

	fmt.Println(oldRows)

	if dataType.Kind() == reflect.Ptr {
		dataType = dataType.Elem()
	}
	if dataType.Kind() != reflect.Struct {
		log.Fatal("Ожидалась структура данных")
		return
	}
	fmt.Println("DELETE ID:", deleteId)
	// Удаление
	if len(deleteId) > 0 {
		for _, id := range deleteId {

			// SQL-запрос
			query := fmt.Sprintf(
				"DELETE %s WHERE %s = @id",
				dataType.Name(),
				dataType.Field(0).Name,
			)
			// Выполняем запрос
			_, err := db.Exec(query, sql.Named("id", id))
			if err != nil {
				errWindow := dialog.NewError(fmt.Errorf("Ошибка удаления строки %v: %v", id, err), window)
				errWindow.Resize(fyne.NewSize(250, 20))
				errWindow.Show()
				continue
			}
		}
	}

	// Добавление и обновление
	for tableIndex, dataRow := range changeRows {
		primaryKey := dataRow[dataType.Field(0).Name]
		if lo.Contains(deleteId, primaryKey) {
			continue
		}
		if primaryKey == "" {

			InsertHeads := make([]string, 0, len(headers)-1)
			InsertDatas := make([]any, 0, len(headers)-1)
			var paramPlaceholders []string
			RowNull := true
			for header, updateData := range dataRow {
				if dataType.Field(0).Name == header {
					continue
				}
				if updateData != "" {
					RowNull = false
				}
				InsertHeads = append(InsertHeads, header)
				paramName := fmt.Sprintf("@%s", header) // Именованный параметр
				paramPlaceholders = append(paramPlaceholders, paramName)
				fmt.Println(paramName, updateData, sql.Named(paramName, updateData))
				InsertDatas = append(InsertDatas, sql.Named(header, updateData))
			}
			if !RowNull {
				query := fmt.Sprintf(
					"INSERT INTO %s (%s) VALUES (%s); SELECT SCOPE_IDENTITY();",
					dataType.Name(),
					strings.Join(InsertHeads, ","),
					strings.Join(paramPlaceholders, ","),
				)
				fmt.Println("Generated Query:", query)
				fmt.Println("Parameter Values:", InsertDatas)

				// Выполняем запрос и получаем новый ID

				var newID string

				err := db.QueryRow(query, InsertDatas...).Scan(&newID)
				if err != nil {
					errWindow := dialog.NewError(fmt.Errorf("Ошибка добавления строки %d: %v", primaryKey, err), window)
					errWindow.Resize(fyne.NewSize(250, 20))
					errWindow.Show()
					continue
				}
				var addRows = make([]string, len(headers))
				addRows[0] = newID
				for i := 1; i < len(headers); i++ {

					if value, exist := changeRows[tableIndex][headers[i]]; exist {
						addRows[i] = value
					}
				}
				oldRows[tableIndex] = addRows
			}
		} else {
			for header, updateData := range dataRow {
				if dataType.Field(0).Name == header {
					continue
				}
				// SQL-запрос
				query := fmt.Sprintf(
					"UPDATE %s SET %s = @newValue WHERE %s = @primaryKeyValue",
					dataType.Name(),
					header,
					dataType.Field(0).Name,
				)
				// Выполняем запрос
				_, err := db.Exec(query, sql.Named("newValue", updateData), sql.Named("primaryKeyValue", primaryKey))
				if err != nil {
					errWindow := dialog.NewError(fmt.Errorf("Ошибка обновления строки %d: %v", primaryKey, err), window)
					errWindow.Resize(fyne.NewSize(250, 20))
					errWindow.Show()
					continue
				}
				oldRows[tableIndex][slices.Index(headers, header)] = updateData
			}

		}

	}

}

func ViewDB(window fyne.Window, NameTable string) {
	fmt.Println(NameTable)
	// Получение данных из базы
	var query string
	var rows interface{}

	switch NameTable {
	case "User":
		query = "EXECUTE GetUser"
		var userRows []Users
		rows = &userRows
	case "Human":
		query = "SELECT * FROM HUMAN"
		var HumanRows []Human
		rows = &HumanRows
	case "Cat":
		query = "SELECT * FROM Cat"
		var CatRows []Cat
		rows = &CatRows
	case "CatFull":
		query = "EXECUTE GetCat"
		var CatFullRows []CatFull
		rows = &CatFullRows
	case "Clothes":
		query = "EXECUTE GetClothes"
		var ClothesRows []Clothes
		rows = &ClothesRows
	case "Weapon":
		query = "EXECUTE GetWeapon"
		var WeaponRows []Weapon
		rows = &WeaponRows
	case "Abilities":
		query = "EXECUTE GetAbilities"
		var AbilitiesRows []Abilities
		rows = &AbilitiesRows
	default:
		log.Fatal("Неизвестная таблица: ", NameTable)
		return
	}

	err := getDataFromDB(query, rows)
	if err != nil {
		log.Fatal("Ошибка при выполнении запроса: ", err)
	}

	displayData(window, rows)
}
