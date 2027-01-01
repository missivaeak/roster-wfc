// import Sortable, { type Options } from "sortablejs";
import makeHandler from "./handlers/makeHandler";
import connect from "./socket/connect";
import "./style.css";
import { assert } from "./utils/assert";

function main() {
  const rosterList = document.querySelector<HTMLUListElement>("#roster-list");
  const availableList = document.querySelector<HTMLUListElement>("#available-list");

  assert(rosterList);
  assert(availableList);

  const { close } = connect(makeHandler);

  document.addEventListener("unload", () => {
    close();
  });

  // const groupOptions = {
  //   name: "player",
  //   put: true,
  // };
  // const options: Options = {
  //   animation: 150,
  //   group: groupOptions,
  //   ghostClass: "opacity-20",
  //   chosenClass: "rotate-2",
  // };
  //
  // const rosterSortable = Sortable.create(rosterList, {
  //   ...options,
  //   onAdd: (event) => {
  //     if (event.target.childElementCount === 20) {
  //       rosterSortable.option("group", { ...groupOptions, put: false });
  //       rosterSortable.option("swap", true);
  //     }
  //   },
  //   onRemove: (event) => {
  //     if (event.target.childElementCount < 20) {
  //       rosterSortable.option("group", { ...groupOptions, put: true });
  //       rosterSortable.option("swap", false);
  //     }
  //   },
  // });
  // Sortable.create(availableList, options);
}

main();
