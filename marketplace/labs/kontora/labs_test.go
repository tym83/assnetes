package main

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"
)

func try(t *testing.T, l *labs, r request, out any) {
	t.Helper()
	in, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := l.answer(string(in))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(raw), out); err != nil {
		t.Fatal(err)
	}
}

const shop = `
Витрина = Новый Развёртывание("Витрина", "Ромашка");
Витрина.Спецификация.Реплики = 3;
Витрина.Спецификация.Отбор.ПоМеткам.Вставить("приложение", "витрина");
Витрина.Спецификация.Шаблон.Метаданные.Метки.Вставить("приложение", "витрина");
Контейнер = Витрина.Спецификация.Шаблон.Спецификация.Контейнеры.Добавить();
Контейнер.Имя = "веб";
Контейнер.Образ = "nginx:1.29-alpine";
Провести(Витрина);
Услуга = Новый Услуга("Витрина", "Ромашка");
Услуга.Спецификация.Отбор.Вставить("приложение", "витрина");
Порт = Услуга.Спецификация.Порты.Добавить();
Порт.Порт = 80;
Провести(Услуга);
`

func TestManifest(t *testing.T) {
	for _, c := range []struct{ from, to, missing string }{
		{"", "", ""},
		{"Реплики = 3", "Реплики = 2", "3 replicas"},
		{"Реплики = 3", "Репликас = 3", "does not understand"},
		{`Отбор.Вставить("приложение", "витрина")`, `Отбор.Вставить("приложение", "касса")`, "does not find the pods"},
		{"Провести(Услуга);", "", "no Service"},
		{"Порт.Порт = 80", "Порт.Порт = 8080", "one port, 80"},
	} {
		var a manifestAnswer
		try(t, &labs{}, request{Lab: "manifest", File: strings.Replace(shop, c.from, c.to, 1)}, &a)
		if (c.missing == "") != (a.Missing == "") || !strings.Contains(a.Missing, c.missing) {
			t.Errorf("%q: %q, want %q", c.to, a.Missing, c.missing)
		}
	}
}

func TestQuery(t *testing.T) {
	const good = `ВЫБРАТЬ П.Подразделение, СУММА(П.ПерезапускиОборот) КАК Перезапусков ИЗ РегистрНакопления.Перезапуски.Обороты КАК П
СГРУППИРОВАТЬ ПО П.Подразделение ИМЕЮЩИЕ СУММА(П.ПерезапускиОборот) > 0 УПОРЯДОЧИТЬ ПО Перезапусков УБЫВ`
	for _, c := range []struct{ from, to, missing string }{
		{"", "", ""},
		{" УБЫВ", "", "comes first"},
		{"ИМЕЮЩИЕ СУММА(П.ПерезапускиОборот) > 0", "", "stay out"},
		{"СУММА(П.ПерезапускиОборот) КАК", "КОЛИЧЕСТВО(*) КАК", "restarted 13 times"},
	} {
		var a queryAnswer
		try(t, &labs{}, request{Lab: "query", File: strings.Replace(good, c.from, c.to, 1)}, &a)
		if (c.missing == "") != (a.Missing == "") || !strings.Contains(a.Missing, c.missing) {
			t.Errorf("%q: %+v, want %q", c.to, a, c.missing)
		}
	}
}

const inspectorModule = `
&ПроверкаЗаполнения(Виды = "Развёртывание", Операции = "Создание, Изменение")
Процедура ОбработкаПроверкиЗаполнения(Объект, Отказ, Контекст) Экспорт
	Если НЕ ЗначениеЗаполнено(Объект.Метаданные.Метки.Получить("ответственный")) Тогда
		Отказ = Истина;
		Сообщить("Кто за это отвечает?");
	ИначеЕсли Объект.Спецификация.Реплики > 5 Тогда
		Отказ = Истина;
		Сообщить("Больше пяти реплик не положено.");
	КонецЕсли;
КонецПроцедуры
`

func TestCheck(t *testing.T) {
	for _, c := range []struct{ from, to, missing string }{
		{"", "", ""},
		{"> 5", "> 10", "scales a deployment with the label to 6, the cluster should refuse"},
		{"> 5", ">= 5", "to 5, the cluster should agree"},
		{`"Создание, Изменение"`, `"Создание, Изменение, Удаление"`, "deletes"},
		{`"Развёртывание"`, `"Развёртывание, Услуга"`, "creates a service"},
		{`Сообщить("Кто за это отвечает?");`, "", "Say why"},
	} {
		var a checkAnswer
		try(t, &labs{}, request{Lab: "check", File: strings.Replace(inspectorModule, c.from, c.to, 1)}, &a)
		if (c.missing == "") != (a.Missing == "") || !strings.Contains(a.Missing, c.missing) {
			t.Errorf("%q: %+v, want %q", c.to, a, c.missing)
		}
	}
}

func operation(name, date, debit, sum string) string {
	return `Операция = Новый Операция("` + name + `", "Бухгалтерия");
Операция.Спецификация.Книга = "Основная";
Операция.Спецификация.Дата = "` + date + `";
Операция.Спецификация.Содержание = "Расширение";
Проводка = Операция.Спецификация.Проводки.Добавить();
Проводка.Дт = "` + debit + `";
Проводка.Кт = "80";
Проводка.Сумма = ` + sum + `;
Провести(Операция);`
}

// step is a request to the office and what it should answer.
type step struct {
	r                request
	refusal, missing string
}

func play(t *testing.T, lab string, steps []step) {
	t.Helper()
	l := &labs{}
	for i, s := range steps {
		s.r.Lab = lab
		var a officeAnswer
		try(t, l, s.r, &a)
		if (s.refusal == "") != (a.Refusal == "") || !strings.Contains(a.Meaning, s.refusal) {
			t.Fatalf("step %d: refusal %q (%s), want %q", i+1, a.Meaning, a.Refusal, s.refusal)
		}
		if strings.ContainsFunc(strings.NewReplacer("Витрина", "", "БП", "", "Сторно", "").Replace(a.Meaning), func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) {
			t.Errorf("step %d: the refusal has no translation: %s", i+1, a.Refusal)
		}
		if (s.missing == "") != (a.Missing == "") || !strings.Contains(a.Missing, s.missing) {
			t.Fatalf("step %d: missing %q, want %q", i+1, a.Missing, s.missing)
		}
		if !a.Agrees {
			t.Errorf("step %d: the cluster and the books differ", i+1)
		}
	}
}

func TestSignature(t *testing.T) {
	play(t, "signature", []step{
		{request{}, "", "runs 2 replicas"},
		{request{Op: "post", User: "lenochka", File: operation("БП-000002", "2026-10-15", "02/Витрина", "3")}, "no account 02", "runs 2 replicas"},
		{request{Op: "post", User: "lenochka", File: operation("БП-000002", "2026-10-15", "01/Витрина", "3")}, "", "waits for the second signature"},
		{request{Op: "approve", User: "lenochka", Name: "bp-000002"}, "somebody else's", "waits"},
		{request{Op: "approve", User: "dimon", Name: "bp-000002"}, "does not sign", "waits"},
		{request{Op: "post", User: "lenochka", File: operation("БП-000002", "2026-10-15", "01/Витрина", "5")}, "nobody edits it", "waits"},
		{request{Op: "approve", User: chief, Name: "bp-000002"}, "", ""},
		{request{Op: "reset"}, "", "runs 2 replicas"},
	})
}

func TestReversal(t *testing.T) {
	play(t, "reversal", []step{
		{request{}, "", "still runs the image"},
		{request{Op: "reverse", User: "lenochka", Name: "bp-000003"}, "", "second signature"},
		{request{Op: "approve", User: chief, Name: "storno-bp-000003"}, "", "October is still open"},
		{request{Op: "reverse", User: "lenochka", Name: "bp-000003"}, "nobody edits it", "October is still open"},
		{request{Op: "close", User: "lenochka", Date: "2026-10-15"}, "", "October is still open"},
		{request{Op: "close", User: "lenochka", Date: "2026-11-30"}, "", "closed too far"},
		{request{Op: "close", User: "lenochka", Date: "2026-10-31"}, "is not one", "closed too far"},
		{request{Op: "close", User: chief, Date: "2026-10-31"}, "", ""},
		{request{Op: "post", User: "dimon", File: operation("БП-000009", "2026-10-30", "01/Витрина", "1")}, "closed through 2026-10-31", ""},
		{request{Op: "reset"}, "", "still runs the image"},
		{request{Op: "reverse", User: "lenochka", Name: "bp-000002"}, "", "second signature"},
		{request{Op: "approve", User: chief, Name: "storno-bp-000002"}, "", "still runs the image"},
	})
}
