import { InfoModal } from "@/InfoModal";
import { ConfigEditor } from "@/config/ConfigEditor";
import { LogStream } from "@/logs/LogStream";
import { ActionIcon, Divider, Flex, Text, Title, Tooltip, useComputedColorScheme, useMantineColorScheme } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { IconBrandGithub, IconInfoCircle, IconMoon, IconSun } from "@tabler/icons-react";

// TODO: Responsive design for smaller screens

export function App() {
	return (
		<Flex direction="column" h="100vh">
			<Header />
			<Divider />
			<Flex flex="1" style={{ overflowY: "hidden" }}>
				<ConfigEditor />
				<Divider orientation="vertical" />
				<LogStream />
			</Flex>
		</Flex>
	);
}

function Header() {
	const { setColorScheme } = useMantineColorScheme();
	const currentColorScheme = useComputedColorScheme();
	const [infoOpened, { open: openInfo, close: closeInfo }] = useDisclosure(false);

	return (
		<Flex align="center" gap="md" justify="space-between" p="md">
			<Flex align="center" gap="md">
				<Title order={3}>Discord Rich Presence for Silo (DRPS)</Title>
				<>
					<Divider orientation="vertical" />
					<Text>Version: v{APP_VERSION}</Text>
				</>
			</Flex>
			<Flex gap="md">
				<Tooltip label={`${currentColorScheme === "light" ? "Dark" : "Light"} Mode`} position="bottom">
					<ActionIcon
						onClick={() => {
							setColorScheme(currentColorScheme === "light" ? "dark" : "light");
						}}
						size="xl"
						variant="default"
					>
						{currentColorScheme === "light" ? <IconMoon size={24} /> : <IconSun size={24} />}
					</ActionIcon>
				</Tooltip>
				<Tooltip label="Silo Server on GitHub" position="bottom">
					<ActionIcon component="a" href="https://github.com/Silo-Server/silo-server" rel="noopener noreferrer" size="xl" target="_blank" variant="default">
						<IconBrandGithub size={24} />
					</ActionIcon>
				</Tooltip>
				<Tooltip label="Info" position="bottom">
					<ActionIcon onClick={openInfo} size="xl" variant="default">
						<IconInfoCircle size={24} />
					</ActionIcon>
				</Tooltip>
				<InfoModal onClose={closeInfo} opened={infoOpened} />
			</Flex>
		</Flex>
	);
}
