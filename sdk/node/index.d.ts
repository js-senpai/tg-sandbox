export interface SandboxConfig {
 readonly protocol_version: 1;
 readonly api_root: string;
 readonly bot_token: string;
 readonly control_key: string;
}
export interface Message {
 message_id: number;
 from: { id: number; is_bot: boolean; first_name: string; username?: string };
 chat: { id: number; type: string; first_name: string };
 date: number;
 text: string;
}
export class Sandbox {
 private constructor();
 static start(options?: {binary?: string; timeout?: number}): Promise<Sandbox>;
 static attach(config: SandboxConfig): Promise<Sandbox>;
 readonly config: SandboxConfig;
 readonly token: string;
 readonly apiRoot: string;
 readonly studioUrl: string;
 readonly adapters: {telegraf(): {telegram: {apiRoot: string}}; grammy(): {client: {apiRoot: string}}};
 botApi<T=unknown>(method: string, params?: Record<string, unknown>): Promise<T>;
 sendMessage(text: string): Promise<Message>;
 messages(): Promise<Message[]>;
 stop(): Promise<void>;
}


