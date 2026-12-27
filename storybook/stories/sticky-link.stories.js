// A link that moves within a board. The pages are written from the site's own
// template (internal/builder/components_resource.go), where the states are listed.
export default { title: "Components/Sticky link" };

export const ToEachKind = { name: "行き先の種類ごと", args: { page: "sticky-link/to-each-kind.html" } };
export const PointedAtAndFocused = { name: "ふつう、マウスを乗せたとき、キーボードで選んだとき", args: { page: "sticky-link/pointed-at-and-focused.html" } };
export const LongName = { name: "長い名前", args: { page: "sticky-link/long-name.html" } };
export const NowhereToLead = { name: "行き先がないとき", args: { page: "sticky-link/nowhere-to-lead.html" } };
