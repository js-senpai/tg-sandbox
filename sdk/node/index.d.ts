export interface SandboxConfig {
 readonly protocol_version: 1;
 readonly api_root: string;
 readonly bot_token: string;
 readonly control_key: string;
}
export interface Message {
 message_id: number;
 from: { id: number; is_bot: boolean; first_name: string; username?: string; language_code?: string; is_premium?: boolean };
 chat: { id: number; type: string; first_name: string };
 date: number;
 text: string;
 edit_date?: number;
 reply_to_message?: Message;
 reply_markup?: {inline_keyboard: Array<Array<{text: string; callback_data: string}>>};
}
export interface ReplyKeyboardState { keyboard: string[][]; one_time_keyboard: boolean; resize_keyboard: boolean; hidden: boolean; }
export interface UserProfile { first_name: string; username?: string; language_code?: string; is_premium?: boolean; }
export interface Account { user: Message['from']; started: boolean; blocked: boolean; shared_identity?: boolean; }
export interface CallbackQuery { id: string; from: Message['from']; message: Message; chat_instance: string; data: string; }
export interface CallbackState { id: string; answered: boolean; text?: string; show_alert: boolean; }
export class Sandbox {
 private constructor();
 static start(options?: {binary?: string; timeout?: number; databasePath?: string}): Promise<Sandbox>;
 static attach(config: SandboxConfig): Promise<Sandbox>;
 readonly config: SandboxConfig;
 readonly token: string;
 readonly botId: number;
 readonly apiRoot: string;
 readonly studioUrl: string;
 readonly adapters: {telegraf(): {telegram: {apiRoot: string}}; grammy(): {client: {apiRoot: string}}};
 botApi<T=unknown>(method: string, params?: Record<string, unknown>): Promise<T>;
 sendMessage(text: string, userId?: number): Promise<Message>;
 createUser(profile: UserProfile): Promise<Account>;
 attachUser(userId: number, sourceBotId: number): Promise<Account>;
 users(): Promise<Account[]>;
 updateUserSettings(userId: number, settings: {blocked?: boolean; is_premium?: boolean}): Promise<Account>;
 clickButton(messageId: number, row: number, column: number): Promise<CallbackQuery>;
 callbacks(): Promise<CallbackState[]>;
 replyKeyboard(chatId: number): Promise<ReplyKeyboardState | null>;
 pressReplyButton(chatId: number, row: number, column: number): Promise<Message>;
 messages(chatId?: number): Promise<Message[]>;
 listBots(): Promise<Message['from'][]>;
 createBot(profile: {first_name: string; username: string}): Promise<Sandbox>;
 forBot(botId: number): Promise<Sandbox>;
 stop(): Promise<void>;
}


