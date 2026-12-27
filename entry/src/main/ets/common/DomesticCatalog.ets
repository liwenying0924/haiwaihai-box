export interface DomesticAppItem {
 label: string;
 bundleName: string;
 category: string;
 probe?: string;
}

// Curated mainland-China consumer apps with HarmonyOS bundle names. The list is
// only an identification catalog: a package still has to be reported installed
// by bundleManager before it can be selected as a domestic direct app.
export const DOMESTIC_APPS: DomesticAppItem[]=[
 // 金融支付（HarmonyOS 原生银行包名）
 {label:'支付宝',bundleName:'com.alipay.mobile.client',category:'金融支付',probe:'alipays://'},
 {label:'云闪付',bundleName:'com.unionpay.hmos.wallet',category:'金融支付'},
 {label:'招商银行',bundleName:'com.cmbchina.harmony',category:'金融支付',probe:'cmbmobilebank://'},
 {label:'中国工商银行',bundleName:'com.icbc.harmonyclient',category:'金融支付',probe:'com.icbc.harmonyclient://'},
 {label:'中国建设银行',bundleName:'com.ccb.mobilebank.hm',category:'金融支付',probe:'ccbapp://'},
 {label:'中国银行',bundleName:'com.boc.bocsoft.mbs.personal',category:'金融支付',probe:'bocmbciphone://h5/detail'},
 {label:'中信银行',bundleName:'cn.citicbank.wap',category:'金融支付',probe:'citicbank://'},
 {label:'中国民生银行',bundleName:'cn.com.cmbc.ohmbank',category:'金融支付',probe:'cmbc://center.mbank'},
 {label:'中国农业银行',bundleName:'com.bankabc.openharmonyapp.release',category:'金融支付',probe:'bankabc://'},
 {label:'邮储银行',bundleName:'com.psbc.mbank.hm',category:'金融支付',probe:'psbc://'},
 {label:'交通银行',bundleName:'com.bankcomm.mobshos',category:'金融支付',probe:'bocom://'},
 {label:'兴业银行',bundleName:'com.cib.cibmbhmos',category:'金融支付',probe:'cibmb://jumpurl'},
 {label:'中国光大银行',bundleName:'com.cebbank.mobile.cembhmwork',category:'金融支付',probe:'cebbank://mobile'},
 {label:'平安银行',bundleName:'com.pingan.bank.pocket',category:'金融支付',probe:'paesuperbank://'},
 {label:'华夏银行',bundleName:'com.hxb.mobile.hm',category:'金融支付',probe:'hxbmb://mb5'},
 {label:'北京银行',bundleName:'com.bankofbeijing.hmobilebanking',category:'金融支付',probe:'bankofbj://95526.mobi'},
 {label:'广发银行',bundleName:'com.cgbchina.xpt.hm',category:'金融支付',probe:'cgb://lua/openxml'},
 {label:'上海银行',bundleName:'cn.com.shbank.mperhm',category:'金融支付',probe:'bankofshanghai://'},
 // 社交通讯与办公
 {label:'微信',bundleName:'com.tencent.wechat',category:'社交通讯',probe:'weixin://'},
 {label:'QQ',bundleName:'com.tencent.mqq',category:'社交通讯',probe:'mqqapi://'},
 {label:'钉钉',bundleName:'com.dingtalk.hmos',category:'社交通讯',probe:'dingtalk://dingtalkclient/open'},
 {label:'微博',bundleName:'com.sina.weibo.stage',category:'社交通讯'},
 {label:'小红书',bundleName:'com.xingin.xhs_hos',category:'社交通讯'},
 {label:'知乎',bundleName:'com.zhihu.hmos',category:'社交通讯'},
 {label:'快手',bundleName:'com.kuaishou.hmapp',category:'社交通讯'},
 {label:'腾讯会议',bundleName:'com.tencent.meeting.app',category:'社交通讯'},
 {label:'WeLink',bundleName:'com.huawei.it.welink',category:'社交通讯'},
 {label:'微信输入法',bundleName:'com.tencent.wetype.hmos',category:'社交通讯',probe:'wetype://'},
 {label:'QQ邮箱',bundleName:'com.tencent.qqmail.hmos',category:'社交通讯',probe:'qqmail://'},
 // 网上购物与生活服务
 {label:'淘宝',bundleName:'com.taobao.taobao4hmos',category:'购物生活',probe:'taobao://'},
 {label:'京东',bundleName:'com.jd.hm.mall',category:'购物生活'},
 {label:'拼多多',bundleName:'com.xunmeng.pinduoduo.hos',category:'购物生活',probe:'pinduoduo://'},
 {label:'闲鱼',bundleName:'com.taobao.idlefish4ohos',category:'购物生活'},
 {label:'唯品会',bundleName:'com.vip.hosapp',category:'购物生活'},
 {label:'什么值得买',bundleName:'com.smzdm.client.hmos',category:'购物生活'},
 {label:'抖音商城',bundleName:'com.ss.hm.ugc.aweme.livelite',category:'购物生活',probe:'snssdk561124://'},
 {label:'京东秒送（达达）',bundleName:'com.dada.shop.hm',category:'购物生活',probe:'imdada://'},
 {label:'叮咚买菜',bundleName:'com.100mi.ddmc',category:'购物生活',probe:'ddxq://'},
 {label:'货拉拉企业版',bundleName:'com.lalamove.huolala.eclienthar',category:'购物生活',probe:'hllenterprise://'},
 {label:'美团',bundleName:'com.sankuai.hmeituan',category:'购物生活',probe:'imeituan://www.meituan.com'},
 {label:'美团外卖',bundleName:'com.meituan.takeaway',category:'购物生活'},
 {label:'大众点评',bundleName:'com.sankuai.dianping',category:'购物生活'},
 {label:'饿了么',bundleName:'me.ele.eleme',category:'购物生活'},
 // 影音阅读与资讯
 {label:'哔哩哔哩',bundleName:'yylx.danmaku.bili',category:'影音阅读',probe:'bilibili://home'},
 {label:'抖音',bundleName:'com.ss.hm.ugc.aweme',category:'影音阅读'},
 {label:'抖音极速版',bundleName:'com.ss.hm.ugc.aweme.lite',category:'影音阅读',probe:'snssdk2329://'},
 {label:'腾讯视频',bundleName:'com.tencent.videohm',category:'影音阅读',probe:'txvideo://'},
 {label:'爱奇艺',bundleName:'com.qiyi.video.hmy',category:'影音阅读'},
 {label:'QQ音乐',bundleName:'com.tencent.hm.qqmusic',category:'影音阅读'},
 {label:'喜马拉雅',bundleName:'com.ximalaya.ting.xmharmony',category:'影音阅读'},
 {label:'起点读书',bundleName:'com.qidian.reader',category:'影音阅读',probe:'qdreader://'},
 {label:'QQ阅读',bundleName:'com.yuewen.qqreaderhm',category:'影音阅读',probe:'uniteqqreader://'},
 {label:'今日头条',bundleName:'com.ss.hm.article.news',category:'影音阅读'},
 {label:'懂车帝',bundleName:'com.ss.dcar.auto',category:'影音阅读'},
 // 出行导航
 {label:'高德地图',bundleName:'com.amap.hmapp',category:'出行导航',probe:'amapuri://'},
 {label:'百度地图',bundleName:'com.baidu.hmmap',category:'出行导航'},
 {label:'滴滴出行',bundleName:'com.sdu.didi.hmos.psnger',category:'出行导航',probe:'didicommon://'},
 {label:'携程',bundleName:'com.ctrip.harmonynext',category:'出行导航'},
 {label:'飞猪',bundleName:'com.fliggy.hmos',category:'出行导航'},
 {label:'去哪儿',bundleName:'com.qunar.hos',category:'出行导航'},
 {label:'同程旅行',bundleName:'com.tongcheng.hmos',category:'出行导航'},
 {label:'航旅纵横',bundleName:'com.umetrip.hm.app',category:'出行导航'},
 {label:'铁路12306',bundleName:'com.chinarailway.ticketingHM',category:'出行导航'},
 {label:'慧通差旅',bundleName:'com.smartcom.itravelhm',category:'出行导航'},
 // 工具与效率
 {label:'WPS移动版',bundleName:'cn.wps.mobileoffice.hap',category:'工具效率',probe:'wpsoffice://wps.cn/root'},
 {label:'夸克',bundleName:'com.quark.ohosbrowser',category:'工具效率',probe:'qklink://'},
 {label:'QQ浏览器',bundleName:'com.tencent.mtthm',category:'工具效率'},
 {label:'百度',bundleName:'com.baidu.baiduapp',category:'工具效率'},
 {label:'豆包',bundleName:'com.larus.nova.hm',category:'工具效率'},
 {label:'千问',bundleName:'com.aliyun.tongyi4ohos',category:'工具效率'},
 // 华为消费者应用
 {label:'华为商城',bundleName:'com.huawei.hmos.vmall',category:'华为应用',probe:'vmall://com.vmall.client'},
 {label:'华为应用市场',bundleName:'com.huawei.hmsapp.appgallery',category:'华为应用',probe:'hiapplink://com.huawei.appmarket'},
 {label:'华为浏览器',bundleName:'com.huawei.hmos.browser',category:'华为应用',probe:'hwbrowser://com.huawei.browser/parameter'},
 {label:'天气',bundleName:'com.huawei.hmsapp.totemweather',category:'华为应用',probe:'hww://www.huawei.com'},
 {label:'图库',bundleName:'com.huawei.hmos.photos',category:'华为应用'},
 {label:'日历',bundleName:'com.huawei.hmos.calendar',category:'华为应用'},
 {label:'文件管理',bundleName:'com.huawei.hmos.files',category:'华为应用',probe:'filemanager://openDirectory'},
 {label:'运动健康',bundleName:'com.huawei.hmos.health',category:'华为应用',probe:'huaweihealth://huaweihealth.app'},
 {label:'智慧生活',bundleName:'com.huawei.hmos.ailife',category:'华为应用',probe:'hilink://smarthome.huawei.com'},
 {label:'华为钱包',bundleName:'com.huawei.hmos.wallet',category:'华为应用',probe:'wallet://com.huawei.hmos.wallet/openwallet'},
 {label:'华为云空间',bundleName:'com.huawei.hmos.clouddrive',category:'华为应用',probe:'hicloud://cloudDrive'},
 {label:'备忘录',bundleName:'com.huawei.hmos.notepad',category:'华为应用'},
 {label:'华为阅读',bundleName:'com.huawei.hmsapp.books',category:'华为应用'},
 {label:'华为视频',bundleName:'com.huawei.hmsapp.himovie',category:'华为应用',probe:'himovie://com.huawei.hmsapp.himovie'},
 {label:'华为音乐',bundleName:'com.huawei.hmsapp.music',category:'华为应用',probe:'hwmusic://com.huawei.hmsapp.music'},
 {label:'畅连',bundleName:'com.huawei.hmos.meetime',category:'华为应用'},
 {label:'华为地图',bundleName:'com.huawei.hmos.maps.app',category:'华为应用',probe:'petalmaps://textSearch'},
 {label:'我的华为',bundleName:'com.huawei.hmos.myhuawei',category:'华为应用',probe:'myhuawei://dispatch'},
 {label:'电子邮件',bundleName:'com.huawei.hmos.email',category:'华为应用'},
 {label:'手机管家',bundleName:'com.huawei.hmos.systemmanagerform',category:'华为应用'},
 // 运营商
 {label:'中国移动',bundleName:'com.chinamobile.cmcc',category:'通信运营商',probe:'cn.10086.app://'},
 {label:'中国电信',bundleName:'com.ct.client.hm',category:'通信运营商',probe:'ctclient://startapp/homepage'},
 // 本机已核实属于国内开发者的其他应用（排除代理/跨境工具）
 {label:'博远手机销售管理',bundleName:'com.boyiyuan.salesassistant',category:'国内应用'},
 {label:'卓易通',bundleName:'com.droi.tong',category:'国内应用',probe:'droitong://'},
 {label:'DSHM',bundleName:'com.dshm.dshclient',category:'国内应用',probe:'dsh://'},
 {label:'简跳',bundleName:'com.jiantiao.personal',category:'国内应用'},
 {label:'轻启',bundleName:'com.tonghongxiang.quietstart',category:'国内应用'},
 {label:'轻启 Pro',bundleName:'com.tonghongxiang.quietstart.pro',category:'国内应用'},
 {label:'轻启商店',bundleName:'com.tonghongxiang.hapstore',category:'国内应用',probe:'qingqi-installer://'},
 {label:'HAP STORE',bundleName:'com.sydxky.hapkit',category:'国内应用',probe:'hapkit://'}
];

export const DOMESTIC_CATALOG_VERSION: number=3;

export function domesticAppLabel(bundleName: string): string {
 const found: DomesticAppItem | undefined=DOMESTIC_APPS.find((item: DomesticAppItem): boolean => item.bundleName===bundleName);
 return found?found.label:bundleName;
}
