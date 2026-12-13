import type {Browser,Page} from 'playwright';
import type {Sandbox,MiniAppLaunchOptions,Message} from './index.js';
import type {WebAppHost} from './webapp.js';
export interface MiniAppBrowserSession {
 readonly page: Page;
 state(): Promise<ReturnType<WebAppHost['state']>>;
 setTheme(scheme:'light'|'dark',params:Record<string,string>):Promise<void>;
 setViewport(height:number,width:number,stable?:boolean):Promise<void>;
 clickMainButton():Promise<void>;
 clickBackButton():Promise<void>;
 flushData():Promise<Message>;
 close():Promise<void>;
}
export function launchMiniAppBrowser(sandbox:Sandbox,browser:Browser,options:{userId:number;url:string;buttonText?:string;launchOptions?:MiniAppLaunchOptions}):Promise<MiniAppBrowserSession>;
