export type ConsoleStatus = {
  backend: { state: "online" | "offline"; checkedAt: string };
  device: { state: "connected" | "disconnected" | "unknown"; lastSeen: string | null };
};

export type ActivityItem = {
  id: string;
  tool: string;
  state: "success" | "error";
  createdAt: string;
};
