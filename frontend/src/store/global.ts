import { create } from "zustand";
import type { Upstream } from "../Api/models";

interface GlobalStore {
    selected_upstream: Upstream | null;

    set_selected_upstream: (upstream: Upstream | null) => void;
    get_selected_upstream: () => Upstream | null;
    update_selected_store: (upstream: Upstream) => void;
}

export const useGlobalStore = create<GlobalStore>((set, get) => ({
    selected_upstream: null,

    set_selected_upstream: (upstream) => set({
        selected_upstream: upstream
    }),

    get_selected_upstream: () => get().selected_upstream,

    update_selected_store: (upstream) => set((state) => ({
        selected_upstream: state.selected_upstream
            ? { ...state.selected_upstream, ...upstream }
            : upstream
    })),
}));