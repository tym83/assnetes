import { fileLab, table } from "./lab.js";

fileLab("check", `&ПроверкаЗаполнения(Виды = "Развёртывание", Операции = "Создание, Изменение, Удаление")
Процедура ОбработкаПроверкиЗаполнения(Объект, Отказ, Контекст) Экспорт

	Если Объект.Спецификация.Реплики > 5 Тогда
		Отказ = Истина;
	КонецЕсли;

КонецПроцедуры
`, (a) => [table(["The change", "The cluster", "What the module says"], a.trials.map((t) => [t.what, t.refused ? "refuses" : "agrees", t.message]))]);
