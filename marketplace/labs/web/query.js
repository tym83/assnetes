import { fileLab, table } from "./lab.js";

fileLab("query", `ВЫБРАТЬ П.Подразделение, П.Под, П.ПерезапускиОборот
ИЗ РегистрНакопления.Перезапуски.Обороты КАК П
`, (a) => [table(a.columns, a.rows ?? [])]);
