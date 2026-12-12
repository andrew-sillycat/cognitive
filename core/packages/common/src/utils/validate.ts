/**
 * 验证工具函数
 * @module @dintal/common/utils/validate
 * @description 提供常用的正则表达式验证,每个验证同时导出正则和函数
 */

// ==================== 网络相关 ====================

/**
 * 外部链接正则表达式
 * @example https:// mailto: tel:
 */
export const externalUrlReg = /^(https?:|mailto:|tel:)/

/**
 * 判断是否为外部链接
 */
export function isExternal(str: string): boolean {
  return externalUrlReg.test(str)
}

/**
 * URL 正则表达式
 */
export const urlReg =
  /^(https?|ftp):\/\/([a-zA-Z0-9.-]+(:[a-zA-Z0-9.&%$-]+)*@)*((25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9][0-9]?)(\.(25[0-5]|2[0-4][0-9]|1[0-9]{2}|[1-9]?[0-9])){3}|([a-zA-Z0-9-]+\.)*[a-zA-Z0-9-]+\.(com|edu|gov|int|mil|net|org|biz|arpa|info|name|pro|aero|coop|museum|[a-zA-Z]{2}))(:[0-9]+)*(\/($|[a-zA-Z0-9.,?'\\+&%$#=~_-]+))*$/

/**
 * 验证 URL
 */
export function validUrl(str: string): boolean {
  return urlReg.test(str)
}

/**
 * 邮箱正则表达式
 */
export const emailReg =
  /^(([^<>()[\]\\.,;:\s@"]+(\.[^<>()[\]\\.,;:\s@"]+)*)|(".+"))@((\[[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\])|(([a-zA-Z\-0-9]+\.)+[a-zA-Z]{2,}))$/

/**
 * 验证邮箱
 */
export function validEmail(str: string): boolean {
  return emailReg.test(str)
}

// ==================== 字母相关 ====================

/**
 * 小写字母正则表达式
 */
export const lowerCaseReg = /^[a-z]+$/

/**
 * 验证小写字母
 */
export function validLowerCase(str: string): boolean {
  return lowerCaseReg.test(str)
}

/**
 * 大写字母正则表达式
 */
export const upperCaseReg = /^[A-Z]+$/

/**
 * 验证大写字母
 */
export function validUpperCase(str: string): boolean {
  return upperCaseReg.test(str)
}

/**
 * 字母正则表达式
 */
export const alphabetsReg = /^[A-Za-z]+$/

/**
 * 验证字母
 */
export function validAlphabets(str: string): boolean {
  return alphabetsReg.test(str)
}

// ==================== 金融相关 ====================

/**
 * 货币金额正则表达式 (正数,不支持千分位分隔符)
 */
export const moneyReg =
  /(?:^[1-9]([0-9]+)?(?:\.[0-9]{1,2})?$)|(?:^(?:0)$)|(?:^[0-9]\.[0-9](?:[0-9])?$)/

/**
 * 验证货币金额
 */
export function validMoney(str: string): boolean {
  return moneyReg.test(str)
}

/**
 * 银行卡号正则表达式
 */
export const bankCardReg = /^[1-9]\d{5,29}$/

/**
 * 验证银行卡号
 */
export function validBankCard(str: string): boolean {
  return bankCardReg.test(str)
}

// ==================== 身份信息相关 ====================

/**
 * 身份证正则表达式 (18位)
 */
export const IDCardReg =
  /^[1-9]\d{5}(?:18|19|20)\d{2}(?:0[1-9]|10|11|12)(?:0[1-9]|[1-2]\d|30|31)\d{3}[\dXx]$/

/**
 * 验证身份证号
 */
export function validIDCard(str: string): boolean {
  return IDCardReg.test(str)
}

/**
 * 中文姓名正则表达式
 */
export const chineseNameReg = /^(?:[\u4E00-\u9FA5·]{2,16})$/

/**
 * 验证中文姓名
 */
export function validChineseName(str: string): boolean {
  return chineseNameReg.test(str)
}

/**
 * 英文姓名正则表达式
 */
export const englishNameReg = /(^[a-zA-Z][a-zA-Z\s]{0,20}[a-zA-Z]$)/

/**
 * 验证英文姓名
 */
export function validEnglishName(str: string): boolean {
  return englishNameReg.test(str)
}

// ==================== 联系方式相关 ====================

/**
 * 手机号正则表达式
 */
export const cellphoneReg = /^(?:(?:\+|00)86)?1\d{10}$/

/**
 * 验证手机号
 */
export function validCellphone(str: string): boolean {
  return cellphoneReg.test(str)
}

/**
 * 座机正则表达式 (国内)
 */
export const telephoneReg = /^(?:(?:\d{3}-)?\d{8}|^(?:\d{4}-)?\d{7,8})(?:-\d+)?$/

/**
 * 验证座机号码
 */
export function validTelephone(str: string): boolean {
  return telephoneReg.test(str)
}

/**
 * 座机、手机号通用正则表达式
 */
export const phoneReg = /(\(\d{3,4}\)|\d{3,4}-|\s)?\d{7,14}/

/**
 * 验证座机或手机号
 */
export function validPhone(str: string): boolean {
  return phoneReg.test(str)
}

// ==================== 车辆相关 ====================

/**
 * 车牌号正则表达式 (新能源)
 */
export const newEnergyCarNumberReg =
  /^[京津沪渝冀豫云辽黑湘皖鲁新苏浙赣鄂桂甘晋蒙陕吉闽贵粤青藏川宁琼使领][A-HJ-NP-Z](?:((\d{5}[A-HJK])|([A-HJK][A-HJ-NP-Z0-9][0-9]{4}))|[A-HJ-NP-Z0-9]{4}[A-HJ-NP-Z0-9挂学警港澳])$/

/**
 * 验证新能源车牌号
 */
export function validNewEnergyCarNumber(str: string): boolean {
  return newEnergyCarNumberReg.test(str)
}

/**
 * 车牌号正则表达式 (非新能源)
 */
export const notEnergyCarNumberReg =
  /^[京津沪渝冀豫云辽黑湘皖鲁新苏浙赣鄂桂甘晋蒙陕吉闽贵粤青藏川宁琼使领][A-HJ-NP-Z][A-HJ-NP-Z0-9]{4}[A-HJ-NP-Z0-9挂学警港澳]$/

/**
 * 验证非新能源车牌号
 */
export function validNotEnergyCarNumber(str: string): boolean {
  return notEnergyCarNumberReg.test(str)
}

// ==================== 账号密码相关 ====================

/**
 * 账号正则表达式 (字母开头,5-16位,字母数字下划线)
 */
export const accountReg = /^[a-zA-Z]\w{4,15}$/

/**
 * 验证账号
 */
export function validAccount(str: string): boolean {
  return accountReg.test(str)
}

/**
 * 弱密码正则表达式 (最少6位,至少包括一个字母、一个数字)
 */
export const weakPasswordReg = /^(?=\S{6,})(?!\d+$)(?![a-zA-Z]+$)[a-zA-Z\d]+$/

/**
 * 验证弱密码
 */
export function validWeakPassword(str: string): boolean {
  return weakPasswordReg.test(str)
}

/**
 * 中等密码正则表达式 (最少8位,至少包括两种字符组合:大写、小写、数字、特殊字符)
 */
export const normalPasswordReg = /^(?![\d]+$)(?![a-zA-Z]+$)(?![^\da-zA-Z]+$).{8,}$/

/**
 * 验证中等密码
 */
export function validNormalPassword(str: string): boolean {
  return normalPasswordReg.test(str)
}

/**
 * 强密码正则表达式 (最少8位,包含大小写字母、数字、特殊字符)
 */
export const strongPasswordReg = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[\W_]).{8,}$/

/**
 * 验证强密码
 */
export function validStrongPassword(str: string): boolean {
  return strongPasswordReg.test(str)
}

// ==================== 文本相关 ====================

/**
 * 汉字正则表达式
 */
export const chineseReg =
  /^(?:[\u3400-\u4DB5\u4E00-\u9FEA\uFA0E\uFA0F\uFA11\uFA13\uFA14\uFA1F\uFA21\uFA23\uFA24\uFA27-\uFA29]|[\uD840-\uD868\uD86A-\uD86C\uD86F-\uD872\uD874-\uD879][\uDC00-\uDFFF]|\uD869[\uDC00-\uDED6\uDF00-\uDFFF]|\uD86D[\uDC00-\uDF34\uDF40-\uDFFF]|\uD86E[\uDC00-\uDC1D\uDC20-\uDFFF]|\uD873[\uDC00-\uDEA1\uDEB0-\uDFFF]|\uD87A[\uDC00-\uDFE0])+$/

/**
 * 验证汉字
 */
export function validChinese(str: string): boolean {
  return chineseReg.test(str)
}

/**
 * 昵称正则表达式 (大小写英文、中文、数字、下划线、减号,不能超过16个字符)
 */
export const nicknameReg = /^[\s-_a-zA-Z0-9\u4E00-\u9FA5]{0,16}$/

/**
 * 验证昵称
 */
export function validNickname(str: string): boolean {
  return nicknameReg.test(str)
}

/**
 * 用户名正则表达式 (大小写英文、中文、下划线,不能超过32个字符)
 */
export const usernameReg = /^[\s_a-zA-Z\u4E00-\u9FA5\d]{0,32}$/

/**
 * 验证用户名
 */
export function validUserName(str: string): boolean {
  return usernameReg.test(str)
}

// ==================== 其他 ====================

/**
 * 火车车次正则表达式
 */
export const trainNumberReg = /^[GCDZTSPKXLY1-9]\d{1,4}$/

/**
 * 验证火车车次
 */
export function validTrainNumber(str: string): boolean {
  return trainNumberReg.test(str)
}

/**
 * 统一社会信用代码正则表达式
 */
export const socialCreditCodeReg = /^[0-9A-HJ-NPQRTUWXY]{2}\d{6}[0-9A-HJ-NPQRTUWXY]{10}$/

/**
 * 验证统一社会信用代码
 */
export function validSocialCreditCode(str: string): boolean {
  return socialCreditCodeReg.test(str)
}

/**
 * MD5 正则表达式 (32位)
 */
export const md5Reg = /^([a-f\d]{32}|[A-F\d]{32})$/

/**
 * 验证 MD5
 */
export function validMd5(str: string): boolean {
  return md5Reg.test(str)
}

/**
 * QQ 号正则表达式
 */
export const qqReg = /^[1-9][0-9]{4,10}$/

/**
 * 验证 QQ 号
 */
export function validQQ(str: string): boolean {
  return qqReg.test(str)
}

/**
 * 微信号正则表达式
 */
export const wxReg = /^[a-zA-Z][-_a-zA-Z0-9]{5,19}$/

/**
 * 验证微信号
 */
export function validWX(str: string): boolean {
  return wxReg.test(str)
}

/**
 * 邮政编码正则表达式 (中国)
 */
export const postcodeReg =
  /^(0[1-7]|1[0-356]|2[0-7]|3[0-6]|4[0-7]|5[1-7]|6[1-7]|7[0-5]|8[013-6])\d{4}$/

/**
 * 验证邮政编码
 */
export function validPostcode(str: string): boolean {
  return postcodeReg.test(str)
}

/**
 * 特殊字符正则表达式
 */
export const specialCharactersReg =
  /[`~!@#$%^&*()_\-+=<>?:"{}|,./;'\\[\]·~！@#￥%……&*（）——\-+={}|《》？：""【】、；''，。、]/im

/**
 * 验证特殊字符
 */
export function validSpecialCharacters(str: string): boolean {
  return specialCharactersReg.test(str)
}
