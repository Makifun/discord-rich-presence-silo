import { discoverSilo, type SiloAccount } from "@/silo/client";
import { SiloAuthContext, type SiloAuthOnAdd, type SiloAuthOnCancel } from "@/silo/SiloAuthContext";
import { Alert, Button, Divider, Flex, Modal, PasswordInput, Select, Text, TextInput } from "@mantine/core";
import { notifications } from "@mantine/notifications";
import { IconAlertCircle } from "@tabler/icons-react";
import { type PropsWithChildren, useCallback, useMemo, useRef, useState } from "react";

export function SiloAuthProvider({ children }: PropsWithChildren) {
	const [opened, setOpened] = useState(false);
	const [url, setUrl] = useState("");
	const [apiKey, setApiKey] = useState("");
	const [discoveredUrl, setDiscoveredUrl] = useState("");
	const [accounts, setAccounts] = useState<SiloAccount[]>([]);
	const [selectedAccountId, setSelectedAccountId] = useState("");
	const [selectedProfileId, setSelectedProfileId] = useState("");
	const [name, setName] = useState("");
	const [error, setError] = useState("");
	const [discovering, setDiscovering] = useState(false);

	const onAddRef = useRef<SiloAuthOnAdd | null>(null);
	const onCancelRef = useRef<SiloAuthOnCancel | null>(null);

	const reset = useCallback(() => {
		setUrl("");
		setApiKey("");
		setDiscoveredUrl("");
		setAccounts([]);
		setSelectedAccountId("");
		setSelectedProfileId("");
		setName("");
		setError("");
		setDiscovering(false);
	}, []);

	const cancel = useCallback(() => {
		setOpened(false);
		reset();
		if (onCancelRef.current) {
			onCancelRef.current();
		}
	}, [reset]);

	const auth = useCallback(
		(onAdd: SiloAuthOnAdd, onCancel?: SiloAuthOnCancel) => {
			onAddRef.current = onAdd;
			onCancelRef.current = onCancel ?? null;
			reset();
			setOpened(true);
		},
		[reset],
	);

	const selectedAccount = useMemo(() => accounts.find((account) => account.id === selectedAccountId), [accounts, selectedAccountId]);

	const discover = useCallback(async () => {
		setError("");
		setDiscovering(true);
		try {
			const result = await discoverSilo(url.trim(), apiKey.trim());
			setDiscoveredUrl(result.url);
			setAccounts(result.accounts);
			const firstAccount = result.accounts.at(0);
			if (firstAccount) {
				setSelectedAccountId(firstAccount.id);
				const profile = firstAccount.profiles.find((p) => p.is_primary) ?? firstAccount.profiles.at(0);
				setSelectedProfileId(profile?.id ?? "");
			}
		} catch (err) {
			if (err && typeof err === "object" && "message" in err) {
				setError(String(err.message));
			} else {
				setError(String(err));
			}
		} finally {
			setDiscovering(false);
		}
	}, [url, apiKey]);

	const confirm = useCallback(() => {
		if (!selectedAccountId) {
			setError("Select an account to monitor");
			return;
		}
		const account = accounts.find((a) => a.id === selectedAccountId);
		const profile = account?.profiles.find((p) => p.id === selectedProfileId);
		const serverName = name.trim() || (account ? `${account.username}${profile ? ` (${profile.name})` : ""}` : "");
		if (onAddRef.current) {
			onAddRef.current({
				url: discoveredUrl || url.trim(),
				apiKey: apiKey.trim(),
				userId: selectedAccountId,
				profileId: selectedProfileId,
				name: serverName,
			});
		}
		notifications.show({
			color: "green",
			title: "Silo server added",
			message: `Monitoring ${serverName}`,
		});
		setOpened(false);
		reset();
	}, [accounts, discoveredUrl, url, apiKey, name, selectedAccountId, selectedProfileId, reset]);

	const profileOptions = useMemo(
		() =>
			(selectedAccount?.profiles ?? []).map((profile) => ({
				value: profile.id,
				label: `${profile.name}${profile.is_primary ? " (Primary)" : ""} (ID: ${profile.id})`,
			})),
		[selectedAccount],
	);

	return (
		<SiloAuthContext.Provider value={auth}>
			{children}
			<Modal centered onClose={cancel} opened={opened} size="lg" title={<Text fw={500}>Add Silo Server</Text>}>
				<Flex direction="column" gap="md">
					<Text c="dimmed" size="sm">
						Enter your Silo Server URL and an administrator API key with the <code>admin:monitor:read</code> scope to discover accounts and profiles.
					</Text>
					<form
						onSubmit={(event) => {
							event.preventDefault();
							void discover();
						}}
					>
						<Flex direction="column" gap="sm">
							<TextInput
								data-autofocus
								label="Server URL"
								onChange={(event) => {
									setUrl(event.currentTarget.value);
								}}
								placeholder="http://127.0.0.1:8090"
								value={url}
							/>
							<PasswordInput
								label="API Key"
								onChange={(event) => {
									setApiKey(event.currentTarget.value);
								}}
								placeholder="sa_..."
								value={apiKey}
							/>
							<Button disabled={!url.trim() || !apiKey.trim()} loading={discovering} type="submit" variant="outline">
								Discover Accounts
							</Button>
						</Flex>
					</form>
					{error && (
						<Alert color="red" icon={<IconAlertCircle size={16} />} title="Silo connection failed" variant="light">
							{error}
						</Alert>
					)}
					{accounts.length > 0 && (
						<>
							<Divider />
							<Select
								data={accounts.map((account) => ({ value: account.id, label: `${account.username} (ID: ${account.id})` }))}
								label="Account"
								onChange={(value) => {
									const accountId = value ?? "";
									setSelectedAccountId(accountId);
									const account = accounts.find((a) => a.id === accountId);
									const profile = account?.profiles.find((p) => p.is_primary) ?? account?.profiles.at(0);
									setSelectedProfileId(profile?.id ?? "");
								}}
								placeholder="Select an account"
								searchable
								value={selectedAccountId}
							/>
							<Select
								clearable
								data={profileOptions}
								description="Leave empty to monitor all profiles on this account"
								label="Profile"
								onChange={(value) => {
									setSelectedProfileId(value ?? "");
								}}
								placeholder="All profiles"
								value={selectedProfileId || null}
							/>
							<TextInput
								label="Name (optional)"
								onChange={(event) => {
									setName(event.currentTarget.value);
								}}
								placeholder={selectedAccount ? selectedAccount.username : "Friendly name"}
								value={name}
							/>
							<Button disabled={!selectedAccountId} onClick={confirm}>
								Add
							</Button>
						</>
					)}
				</Flex>
			</Modal>
		</SiloAuthContext.Provider>
	);
}
