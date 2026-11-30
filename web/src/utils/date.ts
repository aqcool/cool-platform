import {
  endOfMonth,
  endOfToday,
  endOfWeek,
  endOfYesterday,
  format,
  startOfMonth,
  startOfToday,
  startOfWeek,
  subMonths,
} from 'date-fns';

const DATE_TIME_FORMAT = 'yyyy-MM-dd HH:mm:ss';
const DATE_FORMAT = 'yyyy-MM-dd';

export function formatToDateTime(date: string, formatStr = DATE_TIME_FORMAT): string {
  if (date === null || date === undefined || date === '') {
    return ``;
  }
  return format(new Date(Date.parse(date)), formatStr);
}

export function formatToDate(date: string, formatStr = DATE_FORMAT): string {
  if (date === null || date === undefined || date === '') {
    return ``;
  }
  return format(new Date(Date.parse(date)), formatStr);
}

export function timestampToTime(timestamp) {
  const date = new Date(timestamp * 1000);
  const Y = date.getFullYear() + '-';
  const M = (date.getMonth() + 1 < 10 ? '0' + (date.getMonth() + 1) : date.getMonth() + 1) + '-';
  const D = (date.getDate() + 1 <= 10 ? '0' + date.getDate() : date.getDate()) + ' ';
  const h = (date.getHours() + 1 <= 10 ? '0' + date.getHours() : date.getHours()) + ':';
  const m = (date.getMinutes() + 1 <= 10 ? '0' + date.getMinutes() : date.getMinutes()) + ':';
  const s = date.getSeconds() + 1 <= 10 ? '0' + date.getSeconds() : date.getSeconds();
  return Y + M + D + h + m + s;
}

export function formatBefore(oldDate) {
  //当前时间
  const newDate = new Date();
  const newDateTime1 = newDate.getTime(); //含有时分秒
  newDate.setHours(0);
  newDate.setMinutes(0);
  newDate.setSeconds(0);
  newDate.setMilliseconds(0);
  const newDateTime2 = newDate.getTime(); //当前时间,不含有时分秒

  //传递时间
  const oldDateTime1 = oldDate.getTime(); //含有时分秒
  oldDate.setHours(0);
  oldDate.setMinutes(0);
  oldDate.setSeconds(0);
  oldDate.setMilliseconds(0);
  const oldDateTime2 = oldDate.getTime(); //不含有时分秒

  const d1 = (newDateTime1 - oldDateTime1) / 1000;
  const d2 = (newDateTime2 - oldDateTime2) / 1000;

  let res = '';
  if (d2 > 0) {
    //是几天前
    const days = parseInt(d2 / 86400);
    if (days === 1) {
      res = '昨天';
    } else if (days === 2) {
      res = '前天';
    } else {
      res = days + '天前';
    }
  } else {
    //是今天
    const hours = parseInt(d1 / 3600);
    if (hours > 0) {
      res = hours + '小时前';
    } else {
      const minutes = parseInt(d1 / 60);
      if (minutes > 0) {
        res = minutes + '分钟前';
      } else {
        const seconds = parseInt(d1);
        if (seconds > 10) {
          res = seconds + '秒前';
        } else {
          res = '刚刚';
        }
      }
    }
  }
  return res;
}

export function defRangeShortcuts() {
  const nowDate = new Date();
  const dayBase = 86400 * 1000;
  return {
    今天: [startOfToday().getTime(), endOfToday().getTime()] as const,
    昨天: () => {
      return [startOfToday().getTime() - dayBase, endOfYesterday().getTime()] as const;
    },
    近7天: [startOfToday().getTime() - dayBase * 6, endOfToday().getTime()] as const,
    近30天: [startOfToday().getTime() - dayBase * 29, endOfToday().getTime()] as const,
    近90天: [startOfToday().getTime() - dayBase * 89, endOfToday().getTime()] as const,
    本周: () => {
      return [
        startOfWeek(nowDate, { weekStartsOn: 1 }).getTime(),
        endOfWeek(nowDate, { weekStartsOn: 1 }).getTime(),
      ] as const;
    },
    本月: () => {
      return [startOfMonth(nowDate).getTime(), endOfMonth(nowDate).getTime()] as const;
    },
    上月: () => {
      return [
        startOfMonth(subMonths(nowDate, 1)).getTime(),
        endOfMonth(subMonths(nowDate, 1)).getTime(),
      ] as const;
    },
  };
}