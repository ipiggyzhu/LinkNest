const wallSideRegions = [
  'cn', 'chn', 'china', 'mainland china', '中国', '中国大陆', 'beijing', 'shanghai', 'guangzhou', 'shenzhen',
  'hangzhou', 'chengdu', 'chongqing', 'wuhan', 'nanjing', 'suzhou', 'tianjin', '北京', '上海',
  '广州', '深圳', '杭州', '成都', '重庆', '武汉', '南京', '苏州', '天津', '广东', '浙江',
  '江苏', '四川', '湖北', '湖南', '福建', '山东', '河南', '河北', '安徽', '陕西', '辽宁',
  '吉林', '黑龙江', '云南', '贵州', '江西', '广西', '海南', '甘肃', '宁夏', '青海', '新疆',
  '西藏', '内蒙古', '山西',
]

export function isOutsideRegion(region: string) {
  const normalized = region.trim().toLocaleLowerCase()
  return !!normalized && !wallSideRegions.some((location) => normalized.includes(location))
}
