export interface SandboxConfig {
 readonly protocol_version: 1;
 readonly api_root: string;
 readonly bot_token: string;
 readonly control_key: string;
}
export interface MessageEntity { type: string; offset: number; length: number; url?: string; user?: User; language?: string; custom_emoji_id?: string; }
export interface Message {
 message_id: number;
 from?: User;
 sender_chat?: Chat;
 web_app_data?: {data:string;button_text:string};
 invoice?: {title:string;description:string;start_parameter:string;currency:'XTR';total_amount:number};
 refunded_payment?: {currency:'XTR';total_amount:number;invoice_payload:string;telegram_payment_charge_id:string;provider_payment_charge_id?:string};
 successful_payment?: {currency:'XTR';total_amount:number;invoice_payload:string;telegram_payment_charge_id:string;provider_payment_charge_id:string;subscription_expiration_date?:number;is_recurring?:true;is_first_recurring?:true};
 chat: Chat;
 date: number;
 text?: string;
 entities?: MessageEntity[];
 caption?: string;
 caption_entities?: MessageEntity[];
 media_group_id?: string;
 document?: Document;
 photo?: PhotoSize[];
 video?: Video;
 audio?: Audio;
 voice?: Voice;
 animation?: Video;
 video_note?: VideoNote;
 sticker?: Sticker;
 poll?: Poll;
 edit_date?: number;
 business_connection_id?: string;
 sender_business_bot?: User;
 reply_to_message?: Message;
 reply_markup?: {inline_keyboard: Array<Array<{text: string; callback_data: string}>>};
}
export interface User { id: number; is_bot: boolean; first_name: string; username?: string; language_code?: string; is_premium?: boolean; }
export interface Chat { id: number; type: string; first_name?: string; title?: string; username?: string; }
export interface GroupAdminRights { can_change_info?: boolean; can_post_messages?: boolean; can_edit_messages?: boolean; can_restrict_members?: boolean; can_promote_members?: boolean; can_delete_messages?: boolean; }
export interface GroupMembership { status: 'creator' | 'administrator' | 'member' | 'left' | 'restricted' | 'kicked'; can_send_messages: boolean; rights?: GroupAdminRights; promoted_by?: number; }
export interface VirtualGroup { chat: Chat & {type: 'group' | 'supergroup' | 'channel'; title: string}; owner_id: number; members: Record<string, GroupMembership>; messages_disabled?: boolean; description?: string; }
export interface Document { file_id: string; file_unique_id: string; file_name: string; mime_type: string; file_size: number; }
export interface PhotoSize { file_id: string; file_unique_id: string; width: number; height: number; file_size: number; }
export interface FileMedia { file_id: string; file_unique_id: string; file_size: number; }
export interface Video extends FileMedia { width: number; height: number; duration: number; file_name?: string; mime_type?: string; }
export interface Audio extends FileMedia { duration: number; file_name?: string; mime_type?: string; performer?: string; title?: string; }
export interface Voice extends FileMedia { duration: number; mime_type?: string; }
export interface VideoNote extends FileMedia { length: number; duration: number; }
export interface Sticker extends FileMedia { type: 'regular'; width: number; height: number; is_animated: boolean; is_video: boolean; emoji?: string; }
export interface Poll { id: string; question: string; options: {text: string; voter_count: number}[]; total_voter_count: number; is_closed: boolean; is_anonymous: boolean; type: 'regular' | 'quiz'; allows_multiple_answers: boolean; correct_option_id?: number; explanation?: string; }
export interface MediaUpload { type: 'photo' | 'document' | 'video' | 'audio'; bytes: Uint8Array; filename: string; caption?: string; duration?: number; width?: number; height?: number; title?: string; performer?: string; }
export interface MediaReuse { type: 'photo' | 'document' | 'video' | 'audio'; fileId: string; caption?: string; duration?: number; width?: number; height?: number; title?: string; performer?: string; }
export interface SandboxFile { file_id: string; file_unique_id: string; file_size: number; file_path: string; }
export interface ReplyKeyboardState { keyboard: string[][]; one_time_keyboard: boolean; resize_keyboard: boolean; hidden: boolean; }
export interface UserProfile { first_name: string; username?: string; language_code?: string; is_premium?: boolean; }
export interface Account { user: User; started: boolean; blocked: boolean; shared_identity?: boolean; }
export interface CallbackQuery { id: string; from: User; message: Message; chat_instance: string; data: string; }
export interface CallbackState { id: string; answered: boolean; text?: string; show_alert: boolean; }
export interface BusinessBotRights { can_reply?: boolean; can_read_messages?: boolean; can_delete_sent_messages?: boolean; can_delete_all_messages?: boolean; }
export interface BusinessConnection { id: string; user: User; user_chat_id: number; date: number; rights: BusinessBotRights; is_enabled: boolean; }
export interface BusinessChat { business_connection_id: string; chat_id: number; enabled: boolean; last_incoming?: number; }
export interface BusinessMessage extends Message { business_connection_id: string; }
export interface WebhookOptions { secret_token?: string; allowed_updates?: string[]; drop_pending_updates?: boolean; max_connections?: 1; }
export interface WebhookInfo { url: string; has_custom_certificate: boolean; pending_update_count: number; max_connections?: number; ip_address?: string; allowed_updates?: string[]; last_error_date?: number; last_error_message?: string; }
export type CloudStorageOperation = {operation:'set';key:string;value:string}|{operation:'get'|'remove';keys:string[]}|{operation:'get_keys'};
export type CloudStorageResult = boolean|Record<string,string>|string[];
export interface MiniAppInitOptions { authDate?: number; startParam?: string; }
export interface MiniAppLaunchOptions extends MiniAppInitOptions { platform?: 'web' | 'ios' | 'android' | 'tdesktop' | 'macos'; colorScheme?: 'light' | 'dark'; viewportHeight?: number; viewportWidth?: number; }
export interface MiniAppLaunch { url: string; init_data: string; platform: NonNullable<MiniAppLaunchOptions['platform']>; color_scheme: 'light' | 'dark'; theme_params: Record<string,string>; viewport_height: number; viewport_width: number; }
export interface StarsBalance { user_id:number; balance:number; reserved:number; available:number; }
export interface StarsInvoiceOptions { title:string; description:string; payload:string; label:string; amount:number; startParameter?:string; }
export interface StarsSubscription { user_id:number; telegram_payment_charge_id:string; subscription_period:2592000; expires_at:number; auto_renew:boolean; bot_canceled:boolean; ended:boolean; }
export interface StarsPreCheckout { id:string; from:User; currency:'XTR'; total_amount:number; invoice_payload:string; }
export interface StarsTransactionPartner { type:'user'; transaction_type:'invoice_payment'; user:User; invoice_payload:string; }
export interface StarsTransaction { id:string; amount:number; date:number; source?:StarsTransactionPartner; receiver?:StarsTransactionPartner; }
export type ScenarioStep =
 | {op:'send_message';user_id:number;text:string}
 | {op:'expect_message';user_id:number;text:string;timeout_ms?:number}
 | {op:'click_inline';row:number;column:number}
 | {op:'press_reply';user_id:number;row:number;column:number};
export interface ScenarioPlan { version:1; steps:ScenarioStep[]; }
export interface ScenarioStepReport { index:number; op:ScenarioStep['op']; passed:boolean; message_id?:number; code?:'cancelled'|'user_not_found'|'message_not_found'|'action_failed'; http_status?:number; }
export interface ScenarioReport { version:1; passed:boolean; steps:ScenarioStepReport[]; }
export type FaultRule = {method:string;count:number}&(
 | {kind:'error';status:500|503}
 | {kind:'delay';delay_ms:number}
 | {kind:'rate_limit';retry_after:number});
export interface SnapshotInfo { name:string; bytes:number; }
export class Sandbox {
 private constructor();
 static start(options?: {timeout?: number; databasePath?: string}): Promise<Sandbox>;
 static attach(config: SandboxConfig): Promise<Sandbox>;
 readonly config: SandboxConfig;
 readonly token: string;
 readonly botId: number;
 readonly apiRoot: string;
 readonly studioUrl: string;
 readonly adapters: {telegraf(): {telegram: {apiRoot: string}}; grammy(): {client: {apiRoot: string}}};
 botApi<T=unknown>(method: string, params?: Record<string, unknown>): Promise<T>;
 listFaults():Promise<FaultRule[]>;
 setFault(rule:FaultRule):Promise<FaultRule>;
 clearFaults():Promise<boolean>;
 listSnapshots():Promise<SnapshotInfo[]>;
 createSnapshot(name:string):Promise<SnapshotInfo>;
 restoreSnapshot(name:string):Promise<boolean>;
 deleteSnapshot(name:string):Promise<boolean>;
 validateScenario(plan:ScenarioPlan):Promise<ScenarioPlan>;
 importScenario(document:string):Promise<ScenarioPlan>;
 exportScenario(plan:ScenarioPlan):Promise<string>;
 runScenario(plan:ScenarioPlan):Promise<ScenarioReport>;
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
 createGroup(title: string, type: 'group' | 'supergroup' | 'channel', ownerId: number): Promise<VirtualGroup>;
 groups(): Promise<VirtualGroup[]>;
 group(chatId: number): Promise<VirtualGroup>;
 attachGroup(chatId: number, botId: number): Promise<VirtualGroup>;
 setGroupMember(chatId: number, userId: number, status: 'member' | 'administrator' | 'left', options?: {canSendMessages?: boolean; rights?: GroupAdminRights}): Promise<VirtualGroup>;
 groupPrivacy(): Promise<{enabled: boolean}>;
 setGroupPrivacy(enabled: boolean): Promise<{enabled: boolean}>;
 injectGroupMessage(chatId: number, userId: number, text: string, options?: {replyToMessageId?: number}): Promise<Message>;
 editGroupMessage(chatId: number, userId: number, messageId: number, text: string): Promise<Message>;
 setBusinessEligibility(enabled: boolean): Promise<{enabled: boolean}>;
 businessEligibility(): Promise<{enabled: boolean}>;
 setBusinessAccount(userId: number, enabled: boolean): Promise<{user_id: number; enabled: boolean}>;
 businessAccounts(): Promise<number[]>;
 setBusinessConnection(userId: number, enabled: boolean, rights?: BusinessBotRights): Promise<BusinessConnection>;
 businessConnections(): Promise<BusinessConnection[]>;
 selectBusinessChat(id: string, chatId: number, enabled?: boolean): Promise<BusinessChat>;
 businessChats(): Promise<BusinessChat[]>;
 injectBusinessMessage(id: string, chatId: number, text: string): Promise<BusinessMessage>;
 businessMessages(id: string): Promise<BusinessMessage[]>;
 editBusinessCustomerMessage(id: string, chatId: number, messageId: number, text: string): Promise<BusinessMessage>;
 deleteBusinessCustomerMessages(id: string, chatId: number, messageIds: number[]): Promise<boolean>;
 businessReads(id: string): Promise<number[]>;
 businessClock(): Promise<{unix_time: number}>;
 advanceBusinessClock(seconds: number): Promise<{unix_time: number}>;
 allowWebhook(url: string): Promise<{url: string}>;
 webhookAuthorization(): Promise<{url: string}>;
 setWebhook(url: string, options?: WebhookOptions): Promise<boolean>;
 webhookInfo(): Promise<WebhookInfo>;
 deleteWebhook(dropPendingUpdates?: boolean): Promise<boolean>;
 injectDocument(bytes: Uint8Array, filename: string, options?: {userId?: number; caption?: string}): Promise<Message & {document: Document}>;
 injectPhoto(bytes: Uint8Array, filename: string, options?: {userId?: number; caption?: string}): Promise<Message & {photo: PhotoSize[]}>;
 sendDocument(chatId: number, bytes: Uint8Array, filename: string, options?: {caption?: string}): Promise<Message & {document: Document}>;
 sendPhoto(chatId: number, bytes: Uint8Array, filename: string, options?: {caption?: string}): Promise<Message & {photo: PhotoSize[]}>;
 getFile(id: string): Promise<SandboxFile>;
 downloadFile(id: string): Promise<Uint8Array>;
 injectMediaGroup(items: MediaUpload[], options?: {userId?: number}): Promise<Message[]>;
 sendMediaGroup(chatId: number, items: (MediaUpload | MediaReuse)[]): Promise<Message[]>;
 miniAppInitData(userId: number, options?: MiniAppInitOptions): Promise<{init_data: string}>;
 allowMiniApp(url: string): Promise<{url: string}>;
 submitMiniAppData(userId: number, url: string, data: string, buttonText: string): Promise<Message>;
 miniAppStorage(userId:number,url:string,operation:CloudStorageOperation):Promise<CloudStorageResult>;
 miniAppAuthorization(): Promise<{url: string}>;
 miniAppLaunch(userId: number, url: string, options?: MiniAppLaunchOptions): Promise<MiniAppLaunch>;
 starsBalance(userId:number):Promise<StarsBalance>;
 setStarsBalance(userId:number,balance:number):Promise<StarsBalance>;
 sendStarsInvoice(userId:number,options:StarsInvoiceOptions):Promise<Message>;
 createStarsInvoiceLink(options:Omit<StarsInvoiceOptions,'startParameter'>&{subscriptionPeriod?:2592000}):Promise<string>;
 checkoutInvoiceLink(userId:number,link:string,appUrl?:string):Promise<{message_id:number;pre_checkout_query:StarsPreCheckout}>;
 invoiceLinkStatus(userId:number,messageId:number,queryId:string,appUrl?:string):Promise<{status:'pending'|'paid'|'failed'}>;
 checkoutInvoice(userId:number,messageId:number):Promise<StarsPreCheckout>;
 answerPreCheckout(id:string,ok:boolean,errorMessage?:string):Promise<boolean>;
 myStarBalance():Promise<{amount:number}>;
 refundStarPayment(userId:number,chargeId:string):Promise<boolean>;
 editUserStarSubscription(userId:number,chargeId:string,isCanceled:boolean):Promise<boolean>;
 starSubscription(userId:number,chargeId:string):Promise<StarsSubscription>;
 setStarSubscriptionAutoRenew(userId:number,chargeId:string,autoRenew:boolean):Promise<StarsSubscription>;
 starTransactions(options?:{offset?:number;limit?:number}):Promise<{transactions:StarsTransaction[]}>;
 paymentClock():Promise<{unix_time:number}>;
 advancePaymentClock(seconds:number):Promise<{unix_time:number;expired_checkouts:number;renewed_subscriptions:number;ended_subscriptions:number}>;
 listBots(): Promise<User[]>;
 createBot(profile: {first_name: string; username: string}): Promise<Sandbox>;
 forBot(botId: number): Promise<Sandbox>;
 stop(): Promise<void>;
}


