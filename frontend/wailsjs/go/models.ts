export namespace main {
	
	export class ActionResult {
	    success: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new ActionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	    }
	}

}

export namespace models {
	
	export class User {
	    id: number;
	    username: string;
	    role: string;
	    fullName: string;
	    employeeId?: number;
	    isActive: boolean;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new User(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.username = source["username"];
	        this.role = source["role"];
	        this.fullName = source["fullName"];
	        this.employeeId = source["employeeId"];
	        this.isActive = source["isActive"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AuthResponse {
	    success: boolean;
	    message: string;
	    user?: User;
	
	    static createFrom(source: any = {}) {
	        return new AuthResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.success = source["success"];
	        this.message = source["message"];
	        this.user = this.convertValues(source["user"], User);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DirectoryRecord {
	    id: number;
	    kind: string;
	    surname: string;
	    first_name: string;
	    patronymic: string;
	    name: string;
	    ok_code: string;
	    abbreviation: string;
	    house_number: string;
	    apartment_number: string;
	    phone: string;
	    head_surname: string;
	    head_first_name: string;
	    head_patronymic: string;
	    inn: string;
	    payment_account: string;
	    corr_account: string;
	    bank_id: number;
	    street_id: number;
	    city_id: number;
	    item_type_id: number;
	    brand_id: number;
	    serial_number: string;
	    operation_months: number;
	    photo_path: string;
	
	    static createFrom(source: any = {}) {
	        return new DirectoryRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.surname = source["surname"];
	        this.first_name = source["first_name"];
	        this.patronymic = source["patronymic"];
	        this.name = source["name"];
	        this.ok_code = source["ok_code"];
	        this.abbreviation = source["abbreviation"];
	        this.house_number = source["house_number"];
	        this.apartment_number = source["apartment_number"];
	        this.phone = source["phone"];
	        this.head_surname = source["head_surname"];
	        this.head_first_name = source["head_first_name"];
	        this.head_patronymic = source["head_patronymic"];
	        this.inn = source["inn"];
	        this.payment_account = source["payment_account"];
	        this.corr_account = source["corr_account"];
	        this.bank_id = source["bank_id"];
	        this.street_id = source["street_id"];
	        this.city_id = source["city_id"];
	        this.item_type_id = source["item_type_id"];
	        this.brand_id = source["brand_id"];
	        this.serial_number = source["serial_number"];
	        this.operation_months = source["operation_months"];
	        this.photo_path = source["photo_path"];
	    }
	}
	export class LookupItem {
	    id: number;
	    name: string;
	    type?: string;
	
	    static createFrom(source: any = {}) {
	        return new LookupItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	    }
	}
	export class OrderPartInput {
	    partId: number;
	    quantity: number;
	
	    static createFrom(source: any = {}) {
	        return new OrderPartInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.partId = source["partId"];
	        this.quantity = source["quantity"];
	    }
	}
	export class OrderDetail {
	    faults: string[];
	    parts: string[];
	    faultIds: number[];
	    partItems: OrderPartInput[];
	
	    static createFrom(source: any = {}) {
	        return new OrderDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.faults = source["faults"];
	        this.parts = source["parts"];
	        this.faultIds = source["faultIds"];
	        this.partItems = this.convertValues(source["partItems"], OrderPartInput);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OrderInputDTO {
	    id: number;
	    orderNumber: string;
	    itemId: number;
	    clientType: string;
	    clientId: number;
	    masterId: number;
	    acceptanceDate: string;
	    issueDate?: string;
	    warrantyMonths: number;
	    totalCost: number;
	    status: string;
	    quality: string;
	    faultIds: number[];
	    partId?: number;
	    partQuantity: number;
	    parts: OrderPartInput[];
	
	    static createFrom(source: any = {}) {
	        return new OrderInputDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.orderNumber = source["orderNumber"];
	        this.itemId = source["itemId"];
	        this.clientType = source["clientType"];
	        this.clientId = source["clientId"];
	        this.masterId = source["masterId"];
	        this.acceptanceDate = source["acceptanceDate"];
	        this.issueDate = source["issueDate"];
	        this.warrantyMonths = source["warrantyMonths"];
	        this.totalCost = source["totalCost"];
	        this.status = source["status"];
	        this.quality = source["quality"];
	        this.faultIds = source["faultIds"];
	        this.partId = source["partId"];
	        this.partQuantity = source["partQuantity"];
	        this.parts = this.convertValues(source["parts"], OrderPartInput);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class OrderView {
	    id: number;
	    orderNumber: string;
	    itemId: number;
	    itemName: string;
	    clientType: string;
	    clientId: number;
	    clientName: string;
	    masterId: number;
	    masterName: string;
	    acceptanceDate: string;
	    issueDate?: string;
	    warrantyMonths: number;
	    totalCost: number;
	    status: string;
	    quality: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.orderNumber = source["orderNumber"];
	        this.itemId = source["itemId"];
	        this.itemName = source["itemName"];
	        this.clientType = source["clientType"];
	        this.clientId = source["clientId"];
	        this.clientName = source["clientName"];
	        this.masterId = source["masterId"];
	        this.masterName = source["masterName"];
	        this.acceptanceDate = source["acceptanceDate"];
	        this.issueDate = source["issueDate"];
	        this.warrantyMonths = source["warrantyMonths"];
	        this.totalCost = source["totalCost"];
	        this.status = source["status"];
	        this.quality = source["quality"];
	    }
	}
	export class SparePartInputDTO {
	    id: number;
	    article: string;
	    name: string;
	    stockQuantity: number;
	    purchasePrice: number;
	    retailPrice: number;
	    supplierId: number;
	
	    static createFrom(source: any = {}) {
	        return new SparePartInputDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.article = source["article"];
	        this.name = source["name"];
	        this.stockQuantity = source["stockQuantity"];
	        this.purchasePrice = source["purchasePrice"];
	        this.retailPrice = source["retailPrice"];
	        this.supplierId = source["supplierId"];
	    }
	}
	export class SparePartView {
	    id: number;
	    article: string;
	    name: string;
	    stockQuantity: number;
	    purchasePrice: number;
	    retailPrice: number;
	    supplierId: number;
	    supplierName: string;
	
	    static createFrom(source: any = {}) {
	        return new SparePartView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.article = source["article"];
	        this.name = source["name"];
	        this.stockQuantity = source["stockQuantity"];
	        this.purchasePrice = source["purchasePrice"];
	        this.retailPrice = source["retailPrice"];
	        this.supplierId = source["supplierId"];
	        this.supplierName = source["supplierName"];
	    }
	}

}

export namespace repository {
	
	export class Series {
	    labels: string[];
	    values: number[];
	
	    static createFrom(source: any = {}) {
	        return new Series(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.labels = source["labels"];
	        this.values = source["values"];
	    }
	}
	export class Dashboard {
	    revenue: number;
	    total: number;
	    active: number;
	    defectRate: number;
	    monthly: Series;
	    statuses: Series;
	    parts: Series;
	
	    static createFrom(source: any = {}) {
	        return new Dashboard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.revenue = source["revenue"];
	        this.total = source["total"];
	        this.active = source["active"];
	        this.defectRate = source["defectRate"];
	        this.monthly = this.convertValues(source["monthly"], Series);
	        this.statuses = this.convertValues(source["statuses"], Series);
	        this.parts = this.convertValues(source["parts"], Series);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DirectoryRow {
	    id: number;
	    kind: string;
	    values: any[];
	
	    static createFrom(source: any = {}) {
	        return new DirectoryRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.values = source["values"];
	    }
	}
	export class DirectoryTable {
	    columns: string[];
	    rows: DirectoryRow[];
	
	    static createFrom(source: any = {}) {
	        return new DirectoryTable(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = this.convertValues(source["rows"], DirectoryRow);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class TableResult {
	    columns: string[];
	    rows: any[][];
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TableResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.columns = source["columns"];
	        this.rows = source["rows"];
	        this.truncated = source["truncated"];
	    }
	}

}

