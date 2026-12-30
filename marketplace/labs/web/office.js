// The two labs about the ledger share this office.
import { $, element, start, table } from "./lab.js";

const button = (text, act) => {
  const b = element("button", { type: "button" }, text);
  b.addEventListener("click", act);
  return b;
};

export function office(lab, operation = "") {
  start(lab, (ask) => {
    let last;
    const answer = $("#answer");
    const act = (op, more, done) => {
      try {
        last = ask({ lab, op, user: $("#user").value, ...more });
        answer.className = last.refusal ? "bad" : "good";
        answer.replaceChildren(...(last.refusal ? [`Refused. ${last.meaning.replace(/\.?$/, ".")} `, element("span", { lang: "ru", class: "dim" }, last.refusal)] : [done]));
        show();
      } catch (e) {
        answer.className = "bad";
        answer.textContent = e.message;
      }
    };
    const state = (o) => (o.reversed ? `reversed by «${o.reversed}»` : o.accepted ? "accepted" : o.reason);
    const show = () => {
      // The buttons come early, so that a phone shows them without scrolling.
      $("#journal").replaceChildren(table(["Operation", "", "State", "Entries", "Date", "Author", "Approved by"], last.journal.map((o) => [
        element("div", {}, element("span", {}, o.name), element("div", { class: "dim", lang: "ru" }, o.content)),
        o.accepted
          ? button("Reverse", () => act("reverse", { name: o.id }, `The reversal of «${o.name}» is in the journal.`))
          : button("Approve", () => act("approve", { name: o.id }, `«${o.name}» is approved.`)),
        state(o),
        [...(o.entries ?? []), ...(o.document ? ["a manifest"] : [])].join(", "),
        element("span", { class: "date" }, o.date),
        o.author, o.signer,
      ])), ...(last.closed ? [element("p", {}, `The period is closed through ${last.closed}.`)] : []));
      $("#shop").textContent = last.shop;
    };
    const reset = () => {
      if ($("#file")) $("#file").value = operation;
      act("reset", {}, "");
    };
    $("#post")?.addEventListener("click", () => act("post", { file: $("#file").value }, "The operation is in the journal."));
    $("#close")?.addEventListener("click", () => act("close", { date: $("#date").value.trim() }, "The ledger has the new date."));
    $("#reset").addEventListener("click", reset);
    reset();
    return () => last.missing;
  });
}
