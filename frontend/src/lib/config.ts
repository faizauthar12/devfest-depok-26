// The Firebase web config is public by design. nginx serves it at /config.json so one image fits every project.
export type AppConfig = {
	apiKey: string;
	authDomain: string;
	projectId: string;
	appId: string;
};

export async function loadConfig(): Promise<AppConfig> {
	const res = await fetch('/config.json');
	if (!res.ok) throw new Error(`config.json ${res.status}`);
	return (await res.json()) as AppConfig;
}
