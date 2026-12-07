/**
 * 树形数组转平级
 * @date 2023-01-09
 * @returns {array}
 */
export const tree2FlatArray = (tree: any[], childrenKey: string = 'children') => {
  return tree.reduce((arr, item) => {
    const children = item?.[childrenKey] ?? [];
    const obj = item;
    delete obj[childrenKey];
    //解构赋值+默认值
    return arr.concat([obj], tree2FlatArray(children)); //children部分进行递归
  }, []);
};
