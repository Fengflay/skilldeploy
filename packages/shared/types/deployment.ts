export type DeployMethod = "ssh" | "docker" | "agent";

export type DeploymentStatus =
  | "pending"
  | "running"
  | "success"
  | "failed"
  | "cancelled";

export interface DeploymentConfig {
  method: DeployMethod;
  packId: string;
  deviceId: string;
  // SSH-specific
  ssh?: {
    host: string;
    port: number;
    username: string;
    authType: "password" | "key";
  };
  // Docker-specific
  docker?: {
    registry?: string;
    tag?: string;
  };
}

export interface DeploymentLog {
  timestamp: string;
  level: "info" | "warn" | "error";
  message: string;
  step?: string;
}

export interface DeploymentResult {
  id: string;
  status: DeploymentStatus;
  logs: DeploymentLog[];
  startedAt?: string;
  completedAt?: string;
  errorMessage?: string;
}
