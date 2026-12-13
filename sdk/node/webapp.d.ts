import type {MiniAppLaunch,CloudStorageOperation,CloudStorageResult} from './index.js';
export interface WebAppHost {
 state(): {ready:boolean;closed:boolean;expanded:boolean;viewportHeight:number;viewportWidth:number;viewportStableHeight:number;mainButton:{text:string;isVisible:boolean;isActive:boolean;isProgressVisible:boolean};backButton:{isVisible:boolean}};
 setTheme(scheme:'light'|'dark',params:Record<string,string>):void;
 setViewport(height:number,width:number,stable:boolean):void;
 clickMainButton():void;
 clickBackButton():void;
 dispose():void;
}
export function installWebApp(manifest:MiniAppLaunch,options?:{target?:Window;onSendData?:(data:string)=>void;onStorage?:(operation:CloudStorageOperation)=>CloudStorageResult|Promise<CloudStorageResult>;onInvoice?:(link:string)=>'paid'|'failed'|'cancelled'|'pending'|Promise<'paid'|'failed'|'cancelled'|'pending'>}):WebAppHost;
