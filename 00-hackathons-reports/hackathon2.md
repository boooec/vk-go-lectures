# Отчёт по хакатону №2 (проходил 29.04.2023)

## Гапонов Никита, команда №1

## Над каким компонентом работал
Я работал над брокером.

## Что именно я писал и кто работал вместе со мной
Вместе со мной работали Василий, Антон и Роман. Пользуясь опытом с первого хакатона, сначала
мы вместе постарались сформулировать задачи и разделиться по ним. *Василий* и *Антон* взяли на себя
коммуникацию с клиентом и начали писать Middleware аутентификации и ClientHandler, извлекающий
данные из запросов клиента и вызывающий необходимые методы SQLRepo. *Я* же большую часть времени
работал с *Романом*: нашей задачей было реализовать саму БД, обернуть запросы к ней в методы
структуры SQLRepo и реализовать функции, дёргающие процедуры gRPC, предоставленные биржей.

Пока Василий начал писать обработку запросов с клиента, мы с Романом продумали некоторые структуры
и интерфейсы, при помощи которых в дальнейшем handler взаимодействовал с репозиторием.

repo/interface.go:
```golang
type Position struct {
	Ticker string `json:"ticker"`
	Vol    int    `json:"vol"`
}

type Order struct {
	ID     string  `json:"id"`
	Time   int     `json:"time"`
	Ticker string  `json:"ticker"`
	Vol    int     `json:"vol"`
	Price  float64 `json:"price"`
	IsBuy  bool    `json:"is_buy"`
}

type UserStatus struct {
	Balance    int        `json:"balance"`
	Positions  []Position `json:"positions"`
	OpenOrders []Order    `json:"open_orders"`
}

type Repo interface {
	GetStatus(username string) (UserStatus, error)
	CreateDeal(username, dealID string, d deal.Deal) (string, error)
	CancelDeal(username, dealID string) error
	GetHistory(ticker string) ([]deal.Price, error)
}
```

deal/deal.go:
```golang
type Deal struct {
	Ticker string
	Type   string // "BUY" or "SELL"
	Amout  int
	Price  int
}
```

Также мы продумали логику запросов, и Роман принялся их реализовывать. Далее я пообщался с командой
биржи: на всякий случай уточнил, как именно мы должны вызывать методы и что от них ожидать.

Далее я сел писать некий middleware между handler'ом и SQLRepo. Его задумка была в том, чтобы
выполнять логику запросов БД (например, посчитать новый баланс пользователя, посчитать у каких
ценных бумаг и в каком их количестве нужно сменить владельца), которые бы уже выполнялись базой.
Также до/после вызова методов с работой над БД мой middleware бы вызывал процедуры gRPC. Например,
при запросе Cancel(...) handler'ом сначала вызывалась моя функция, которая вызывала обработку
удаления нужных значений у БД, а затем Cancel из gRPC. Также в планах было реализовать возможность
откатить изменения в БД, если процедура gRPC вернула ошибку.

Однако затем структуру проекта было решено пересмотреть (тут явно недочёт в изначальном
планировании). Как преимущество, внедренее моего middleware'а позволило писать код параллельно в
разных файлах. В качестве недостатка же мы подметили не особую читаемость кода: нам показалось
более логичным решением реализовать у handler'а приватные методы, которые и будут вызывать gRPC. А
логику запросов полностью перенести в SQLRepo. На время разработки я всё же писал этот middleware,
который затем мы переформатировали в отдельные методы handler'а и SQLRepo. Попутно с написанием
мною методов для размещения нового запроса на бирже и его отмены, Антон думал над обработкой
процедуры Results. Также периодически я получал от Василия некоторые требования к интерфейсу
SQLRepo: на добавление нового пользователя в БД, проверку валидности пользователя и пароля. Его
потребности я описывал в интерфейсе, по которому Роман дописывал необходимый функционал. Также в
интерфейс были позже добавлены методы для добавления в БД статистики и обновления данных после
совершения сделок.
```golang
type Repo interface {
    ...
	UpdateDeal(d *exchange.Deal) error
	UpdateOHLCV(ohlcv *exchange.OHLCV) error
	CreateUser(username, password string) error
	CheckUser(username, password string) (string, error)
}
```

На этом моменте мы с Романом продумывали логику Update'а, которая вылилась в метод UpdateDeal:
```golang
func (repo *SQLRepo) UpdateDeal(d *exchange.Deal) error {
	// delete from request
	_, err := repo.DB.Exec("DELETE FROM hakaton.`request` WHERE id = ? AND user_id = ?", d.ID, d.ClientID)
	if err != nil {
		return err
	}
	// int64 to string
	dType := fmt.Sprintf("%d", d.Type)
	// insert into orders_history
	_, err = repo.DB.Exec("INSERT INTO hakaton.`orders_history` (id, time, user_id, ticker, vol, price, is_buy) VALUES (?, ?, ?, ?, ?, ?, ?)",
		d.ID, d.Time, d.ClientID, d.Ticker, d.Amount, d.Price, dType == "BUY")
	if err != nil {
		return err
	}

	// get balance from clients by user_id
	var balance int
	err = repo.DB.QueryRow("SELECT balance FROM hakaton.`clients` WHERE id = ?", d.ClientID).Scan(&balance)
	if err != nil {
		return err
	}

	//int32 to int
	Amount := int(d.Amount)
	Price := int(d.Price)
	if Amount*Price > balance {
		if !d.Partial {
			return nil
		}
		Amount = balance / Price
	}
	var ResultPrice int
	if dType == "BUY" {
		ResultPrice = balance - Amount*Price
	} else {
		ResultPrice = balance + Amount*Price
	}
	// get vol from positions by user_id and ticker
	var vol int
	err = repo.DB.QueryRow("SELECT vol FROM hakaton.`positions` WHERE user_id = ? AND ticker = ?", d.ClientID, d.Ticker).Scan(&vol)
	if err != nil {
		return err
	}
	if dType == "BUY" {
		vol += Amount
	} else {
		vol -= Amount
	}
	if vol < 0 {
		return errors.New("vol < 0")
	}
	if vol == 0 {
		// delete from positions
		_, err = repo.DB.Exec("DELETE FROM hakaton.`positions` WHERE user_id = ? AND ticker = ?", d.ClientID, d.Ticker)
		if err != nil {
			return err
		}
		// update clients
		_, err = repo.DB.Exec("UPDATE hakaton.`clients` SET balance = ? WHERE id = ?", ResultPrice, d.ClientID)
		if err != nil {
			return err
		}
		return nil
	}
	// val > 0
	// update clients
	_, err = repo.DB.Exec("UPDATE hakaton.`clients` SET balance = ? WHERE id = ?", ResultPrice, d.ClientID)
	if err != nil {
		return err
	}

	// update positions
	_, err = repo.DB.Exec("UPDATE hakaton.`positions` SET vol = ? WHERE user_id = ? AND ticker = ?",
		vol, d.ClientID, d.Ticker)
	if err != nil {
		return err
	}
	return nil
}
```

Затем мы в основном писали не более чем на 2-х компах одноврменно, т.к. основные задачи были
выполнены и оставалась обработка статистики и проверка работы с клиентом и биржей.

## С какими проблемами/трудностями мы встрелились
Основной проблемой стала недостаточная спланированность нашей части проекта, однако на прошлом
хакатоне с этим было ещё хуже. Сказывалось это в том, что интерфейс для работы с БД мы обновляли
по ходу разработки (хотя в целом это можно было описать сразу), периодически при этом отвлекая
Романа от работы. Также мы совсем забыли о том, что .proto описал (а генератор сгенерировал)
структуру сделки (Deal), которыю мы по незнанию продублировали в коде (из-за этого потом пришлось
в некоторых местах перекастовывать наш Deal в другой Deal, а типы некоторых полей в них отличались,
например ID мы хранили строкой, а в .proto был прописан int).

## Какие знания мне пригодились, какие знания я применял
В целом пригодились знания gRPC, чтобы вызывать процедуры и примерно представлять задачи команды
биржи (это пару раз пригодилось при разговорах с ними). Взаимодействие с БД SQL, хотя запросы были
достаточно простыми и в основном их писал Роман. Также пару раз я помогал Василию: без знания того,
как работает gorillamux и как обрабатываются HTTP запросы, я бы не понял его код.

## Каких знаний мне не хватило и пришлось быстро гуглить, читать доку, разбираться
В целом моих знаний мне было достаточно. Проблемы могли возникнуть в случае, если бы до хакатона я
не познакомился с gRPC.

## Что получилось, почему?
Получилось вызвать процедуры биржи, потому что gRPC по сути гарантирует нам вызов процедур с
фиксированными входными переменными и фиксированным результатом.

Создать БД и реализовать взаимодействие с ней, потому что это в целом не сложная задача и у нас с
Романом был опыт в этом.

## Что не получилось, почему?
Не получилось "подружиться" с клиентом, ведь мы не использовали gRPC, а предпочли просто
переадресовывать HTTP запросы с json'ами. Не я писал эту часть, но по словам коллег проблемы в том
числе были и в неверном именовании некоторых полей структур, передаваемых в виде json'ов.

## Что лично я мог бы сделать лучше в следующий раз?
Получше продумать какую конкретно задачу я буду писать и спланировать время, которое это может
занять. В этот раз получилось так, что приличную часть времени я сидел практически без дела.

## Что мы, как команда, могли бы сделать лучше в следующий раз?
Прогресс в сравении с первым хакатоном точно есть, но всё равно виден недостаток планирования
как локального API (между handler'ом и SQLRepo были небольшие проблемы, но их удалось быстро
починить), так и "внешнего" (проблемы связи с клиентом).
