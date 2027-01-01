// import Sortable, { type Options } from "sortablejs";
import "./style.css";
import { assert } from "./utils/assert";

function main() {
  const rosterList = document.querySelector<HTMLUListElement>("#roster-list");
  const availableList = document.querySelector<HTMLUListElement>("#available-list");

  assert(rosterList);
  assert(availableList);

  const listClasses = "bg-gray-300 dark:bg-gray-600 rounded-lg h-120 grid grid-flow-col grid-rows-10 gap-4 p-2";
  // const listItemClasses = "bg-gray-100 dark:bg-gray-400 rounded-lg shadow-md grid content-center p-2";
  rosterList.className = `${listClasses} slots-20-gray-200 dark:slots-20-gray-500`;
  availableList.className = `${listClasses}`;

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
