import { addons } from "storybook/manager-api";

// The panel holds controls and actions, and a built page has neither.
addons.setConfig({ layoutCustomisations: { showPanel: () => false } });
