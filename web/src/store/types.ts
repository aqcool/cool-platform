import type { IAsyncRouteState } from '@/store/modules/asyncRoute'
import type { IUserState } from '@/store/modules/user'
import type { ITabsViewState } from '@/store/modules/tabsView'
import type { IDictState } from '@/store/modules/dict'

export interface IStore {
  asyncRoute: IAsyncRouteState
  user: IUserState
  tabsView: ITabsViewState
  dict: IDictState
  count: number
}
