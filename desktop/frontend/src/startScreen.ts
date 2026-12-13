// Decides where the desktop app opens and whether live mode starts on.
// Live mode is one global setting, remembered in localStorage as "on"/"off".

export type StartScreen = "connect" | "inventory";

export const LIVE_KEY = "cloudripper-live";

export interface Start {
    screen: StartScreen;
    live: boolean;
}

// anyConnected: at least one cloud is connected (saved, environment, or detected AWS profiles).
// stored: the remembered live setting, or null if the user never changed it.
export function chooseStart(anyConnected: boolean, stored: string | null): Start {
    if (!anyConnected) {
        return { screen: "connect", live: false };
    }
    return { screen: "inventory", live: stored !== "off" };
}

export function liveSetting(live: boolean): string {
    return live ? "on" : "off";
}
