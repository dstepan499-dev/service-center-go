import {main} from '../models';
import {models} from '../models';
import {repository} from '../models';

export function ChangePassword(arg1:string,arg2:string):Promise<main.ActionResult>;

export function CreateOrder(arg1:models.OrderInputDTO):Promise<main.ActionResult>;

export function CreateSparePart(arg1:models.SparePartInputDTO):Promise<main.ActionResult>;

export function DeleteDirectoryRecord(arg1:string,arg2:number):Promise<main.ActionResult>;

export function DeleteOrder(arg1:number):Promise<main.ActionResult>;

export function DeleteSparePart(arg1:number):Promise<main.ActionResult>;

export function ExecuteSQL(arg1:string):Promise<repository.TableResult>;

export function ExportCSV(arg1:repository.TableResult):Promise<main.ActionResult>;

export function ExportChart(arg1:string):Promise<main.ActionResult>;

export function GetAnalytics(arg1:string,arg2:string):Promise<repository.Dashboard>;

export function GetClientsLookup():Promise<Array<models.LookupItem>>;

export function GetCurrentUser():Promise<models.User>;

export function GetDirectory(arg1:string):Promise<repository.DirectoryTable>;

export function GetDirectoryLookups(arg1:string):Promise<Record<string, Array<models.LookupItem>>>;

export function GetDirectoryRecord(arg1:string,arg2:number):Promise<models.DirectoryRecord>;

export function GetFaultsLookup():Promise<Array<models.LookupItem>>;

export function GetItemsLookup():Promise<Array<models.LookupItem>>;

export function GetMastersLookup():Promise<Array<models.LookupItem>>;

export function GetOrderComposition(arg1:number):Promise<models.OrderDetail>;

export function GetOrders():Promise<Array<models.OrderView>>;

export function GetPartsLookup():Promise<Array<models.LookupItem>>;

export function GetSpareParts():Promise<Array<models.SparePartView>>;

export function GetSuppliersLookup():Promise<Array<models.LookupItem>>;

export function Login(arg1:string,arg2:string):Promise<models.AuthResponse>;

export function Logout():Promise<boolean>;

export function SaveDirectoryRecord(arg1:models.DirectoryRecord):Promise<main.ActionResult>;

export function UpdateOrder(arg1:models.OrderInputDTO):Promise<main.ActionResult>;

export function UpdateSparePart(arg1:models.SparePartInputDTO):Promise<main.ActionResult>;
