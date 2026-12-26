// One made-up example mapping in each of its two layouts. The pages are written
// from the site's own template (internal/builder/components.go), where the
// states are listed.
export default { title: "Components/Example mapping" };

export const Board = { name: "ボード", args: { page: "example-mapping/board.html" } };
export const List = { name: "リスト", args: { page: "example-mapping/list.html" } };
