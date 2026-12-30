// Every lab is solved the way a learner would, and first answered wrongly:
// a check has to refuse a wrong answer and accept a right one.
import { expect, test } from "@playwright/test";

const LABS = ["manifest", "query", "check", "signature", "reversal"];

test.beforeEach(async ({ page, baseURL }) => {
  page.on("pageerror", (e) => { throw e; });
  // Nothing may come from another host.
  await page.route((url) => url.origin !== new URL(baseURL).origin, (route) => { throw new Error(`the page asks ${route.request().url()}`); });
});

async function open(page, lab) {
  await page.goto(`/lab/${lab}.html`);
  await expect(page.locator("body")).toHaveAttribute("data-ready", "true");
}

async function check(page, verdict) {
  await page.getByRole("button", { name: "Check my work" }).click();
  await expect(page.locator("#verdict")).toHaveText(verdict);
}

const press = (page, name) => page.getByRole("button", { name, exact: true }).click();
const as = (page, user) => page.getByLabel("You act as").selectOption(user);
const row = (page, name) => page.locator("#journal tbody tr").filter({ has: page.getByText(name, { exact: true }) });
const inRow = (page, name, button) => row(page, name).getByRole("button", { name: button }).click();

async function replace(page, ...changes) {
  const file = page.locator("#file");
  let text = await file.inputValue();
  for (const [from, to] of changes) {
    expect(text).toMatch(from);
    text = text.replace(from, to);
  }
  await file.fill(text);
}

const service = (label) => `
Услуга = Новый Услуга("Витрина", "Ромашка");
Услуга.Спецификация.Отбор.Вставить("приложение", "${label}");
Порт = Услуга.Спецификация.Порты.Добавить();
Порт.Порт = 80;
Провести(Услуга);
`;

async function solveManifest(page) {
  await replace(page, [/Реплики = 1/, "Реплики = 3"], [/$/, service("витрина")]);
}

test("the first document", async ({ page }) => {
  await open(page, "manifest");
  await press(page, "Translate");
  await expect(page.locator("#result")).toContainText("kind: Deployment");
  await check(page, /should run 3 replicas/);
  await replace(page, [/Реплики = 1/, "Реплики = 3"]);
  await check(page, "There is no Service (Услуга).");
  await replace(page, [/$/, service("касса")]);
  await check(page, /does not find the pods/);
  await press(page, "Start over");
  await solveManifest(page);
  await check(page, "Done.");
  await expect(page.locator("#result")).toContainText("prilozhenie: vitrina");
});

test("the report", async ({ page }) => {
  await open(page, "query");
  await press(page, "Run the query");
  await expect(page.locator("#result tbody tr")).toHaveCount(8);
  await check(page, /two columns/);
  const report = (rest) => `ВЫБРАТЬ П.Подразделение, СУММА(П.ПерезапускиОборот) КАК Перезапусков ИЗ РегистрНакопления.Перезапуски.Обороты КАК П СГРУППИРОВАТЬ ПО П.Подразделение ${rest}`;
  await page.locator("#file").fill(report(""));
  await check(page, /stay out of the report/);
  await page.locator("#file").fill(report("ИМЕЮЩИЕ СУММА(П.ПерезапускиОборот) > 0 УПОРЯДОЧИТЬ ПО Перезапусков"));
  await check(page, /comes first/);
  await page.locator("#file").fill(report("ИМЕЮЩИЕ СУММА(П.ПерезапускиОборот) > 0 УПОРЯДОЧИТЬ ПО Перезапусков УБЫВ"));
  await check(page, "Done.");
});

test("the check", async ({ page }) => {
  await open(page, "check");
  await press(page, "Try the changes");
  await expect(page.locator("#result tbody tr")).toHaveCount(6);
  await check(page, /without the label, the cluster should refuse/);
  await replace(page, [/\tЕсли Объект/, `\tЕсли НЕ ЗначениеЗаполнено(Объект.Метаданные.Метки.Получить("ответственный")) Тогда
\t\tОтказ = Истина;
\t\tСообщить("Кто отвечает за развёртывание?");
\tИначеЕсли Объект`]);
  await check(page, /Say why/);
  await replace(page, [/(5 Тогда\n\t\tОтказ = Истина;)/, `$1\n\t\tСообщить("Больше пяти реплик нельзя.");`]);
  await check(page, /deletes a deployment without the label, the cluster should agree/);
  await replace(page, [/, Удаление/, ""]);
  await check(page, "Done.");
});

test("the second signature", async ({ page }) => {
  await open(page, "signature");
  await check(page, /runs 2 replicas by the books/);
  await press(page, "Post the operation");
  await expect(page.locator("#answer")).toContainText("Refused.");
  await replace(page, [/Дт = ""/, 'Дт = "01/Витрина"'], [/Кт = ""/, 'Кт = "80"'], [/Сумма = 0/, "Сумма = 3"]);
  await press(page, "Post the operation");
  await expect(row(page, "БП-000002")).toContainText("it waits for the second signature");
  await check(page, /does not take it/);
  await inRow(page, "БП-000002", "Approve");
  await expect(page.locator("#answer")).toContainText("the second signature has to be somebody else's");
  await as(page, "dimon");
  await inRow(page, "БП-000002", "Approve");
  await expect(page.locator("#answer")).toContainText("dimon does not sign");
  await check(page, /does not take it/);
  await as(page, "tamara.petrovna");
  await inRow(page, "БП-000002", "Approve");
  await expect(page.locator("#shop")).toContainText("replicas: 5");
  await check(page, "Done.");
  await press(page, "Start over");
  await check(page, /runs 2 replicas by the books/);
});

test("the reversal", async ({ page }) => {
  await open(page, "reversal");
  await check(page, /still runs the image/);
  await inRow(page, "БП-000002", "Reverse");
  await as(page, "tamara.petrovna");
  await inRow(page, "Сторно БП-000002", "Approve");
  await expect(page.locator("#shop")).toContainText("replicas: 2");
  await check(page, /still runs the image/);
  await press(page, "Start over");
  await as(page, "lenochka");
  await inRow(page, "БП-000003", "Reverse");
  await as(page, "tamara.petrovna");
  await inRow(page, "Сторно БП-000003", "Approve");
  await expect(row(page, "БП-000003")).toContainText("reversed by");
  await check(page, /October is still open/);
  await page.getByLabel("Close the period through").fill("October");
  await press(page, "Close");
  await expect(page.locator("#answer")).toContainText("is not a date");
  await page.getByLabel("Close the period through").fill("2026-12-31");
  await press(page, "Close");
  await check(page, /closed too far/);
  await as(page, "dimon");
  await page.getByLabel("Close the period through").fill("2026-10-31");
  await press(page, "Close");
  await expect(page.locator("#answer")).toContainText("dimon is not one");
  await as(page, "tamara.petrovna");
  await press(page, "Close");
  await check(page, "Done.");
});

test("a broken file is answered with what is wrong with it", async ({ page }) => {
  for (const lab of LABS.slice(0, 3)) {
    await open(page, lab);
    await page.locator("#file").fill("Если Тогда (");
    await check(page, /[а-я]/i);
    await expect(page.locator("#verdict")).toHaveClass("bad");
  }
});

test("the list links every lab, shows what is done, and fits the screen", async ({ page }) => {
  await open(page, "manifest");
  await solveManifest(page);
  await check(page, "Done.");
  await page.goto("/lab/");
  await expect(page.locator("#labs li", { hasText: "The first document" })).toContainText("Done.");
  await expect(page.locator("#labs a")).toHaveCount(LABS.length);
  for (const path of ["/", "/handbook/", "/handbook/install.html", "/lab/", ...LABS.map((l) => `/lab/${l}.html`)]) {
    await page.goto(path);
    const [content, screen] = await page.evaluate(() => [document.documentElement.scrollWidth, document.documentElement.clientWidth]);
    expect(content, `${path} is wider than the screen`).toBeLessThanOrEqual(screen);
  }
});
