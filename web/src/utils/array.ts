export function delNullProperty(obj) {
  for (const i in obj) {
    if (obj[i] === undefined || obj[i] === null || obj[i] === '') {
      delete obj[i];
    } else if (obj[i].constructor === Object) {
      if (Object.keys(obj[i]).length === 0) delete obj[i];
      delNullProperty(obj[i]);
    } else if (obj[i].constructor === Array) {
      if (Array.prototype.isPrototypeOf(obj[i]) && obj[i].length === 0) {
        delete obj[i];
      } else {
        for (let index = 0; index < obj[i].length; index++) {
          if (
            obj[i][index] === undefined ||
            obj[i][index] === null ||
            obj[i][index] === '' ||
            JSON.stringify(obj[i][index]) === '{}'
          ) {
            obj[i].splice(index, 1);
            index--;
          }
          if (obj[i][index] === undefined || obj[i][index].constructor !== undefined) {
            continue;
          }
          if (obj[i][index].constructor === Object || obj[i][index].constructor === Array) {
            delNullProperty(obj[i][index]);
          }
        }
      }
    }
  }
  return obj;
}

export function encodeParams(obj) {
  const arr = [];
  for (const p in obj) {
    // @ts-ignore
    arr.push(encodeURIComponent(p) + '=' + encodeURIComponent(obj[p]));
  }
  return arr.join('&');
}
