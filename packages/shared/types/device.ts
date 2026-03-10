export type DeviceStatus = "online" | "offline" | "deploying";

export interface DeviceInfo {
  id: string;
  name: string;
  hostname?: string;
  ip?: string;
  deployMethod: "ssh" | "docker" | "agent";
  status: DeviceStatus;
  osInfo: {
    platform?: string;
    arch?: string;
    version?: string;
  };
  claudeVersion?: string;
  lastHeartbeat?: string;
  installedSkills?: string[];
}

export interface AgentHeartbeat {
  agentId: string;
  status: DeviceStatus;
  systemInfo: {
    platform: string;
    arch: string;
    hostname: string;
    uptime: number;
    memoryUsage: number;
    nodeVersion?: string;
  };
  installedSkills: Array<{
    name: string;
    version: string;
  }>;
  timestamp: string;
}

export interface AgentCommand {
  type: "install" | "uninstall" | "update" | "restart";
  jobId: string;
  skills?: Array<{
    name: string;
    version: string;
    contentMd: string;
  }>;
}
