import { createContext, useContext } from "react";

export interface SiloServerConfig {
	url: string;
	apiKey: string;
	userId: string;
	profileId: string;
	name: string;
}

export type SiloAuthOnAdd = (server: SiloServerConfig) => void;
export type SiloAuthOnCancel = () => void;
export type SiloAuth = (onAdd: SiloAuthOnAdd, onCancel?: SiloAuthOnCancel) => void;

export const SiloAuthContext = createContext<SiloAuth | null>(null);

export function useSiloAuth() {
	const siloAuth = useContext(SiloAuthContext);
	if (!siloAuth) {
		throw new Error("useSiloAuth must be used within a SiloAuthProvider");
	}
	return siloAuth;
}
