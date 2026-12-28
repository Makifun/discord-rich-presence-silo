import { apiRequest } from "@/common/api";

export interface SiloProfile {
	id: string;
	name: string;
	is_primary: boolean;
}

export interface SiloAccount {
	id: string;
	username: string;
	profiles: SiloProfile[];
}

export interface SiloDiscovery {
	url: string;
	accounts: SiloAccount[];
}

export async function discoverSilo(url: string, apiKey: string) {
	return await apiRequest<SiloDiscovery>("POST", "silo/discover", { url, apiKey });
}
