from uuid import UUID
from . import state
from . import constants
import random

class Game:
    def __init__(self, game_id: UUID, amount: int):
        self.game_id = game_id
        self.state = state.GameState(amount=amount)

    def zhicai(self):
        cai = tuple(sorted(random.randint(1, 6) for _ in range(3)))
        self.state.players[self.state.turn].ltst_zhicai = cai
        self.state.cai_record.append(state.RolledCai(
            player=self.state.turn,
            cai=cai,
        ))

    def analyze_cai(self) -> state.CaiAnlys:
        total_players = len(self.state.players)
        turn = self.state.turn
        zc = self.state.players[turn].ltst_zhicai
        zbc = self.state.players[turn].zhenbencai
        can_walk = True
        match constants.CAI_MAP[zc].type:
            case constants.SHANG_CAI:
                own_sc = constants.CAI_MAP[zc].n
                self.state.players[turn].scores += own_sc
                own_su = state.ScoreUpdate(
                    player=turn,
                    score_change=own_sc
                )
                place_pn = constants.CAI_MAP[zc].n # the number of place horses
                walk_sn = constants.CAI_MAP[zc].caishu # the steps of walk horses
                actor = turn

                for piece in self.state.players[actor].pieces:
                    if piece.pos == -1:
                        can_walk = False
                        break
                
                if zbc != None and constants.CAI_MAP[zc].caishu == constants.CAI_MAP[zbc].caishu:
                    place_pn += 2
                
                if zc in constants.GUI_CAI:
                    self.state.turn_stack.append(state.TurnEle(
                        reason=constants.HH_GUI_CAI,
                        player=turn,
                    ))

                ca = state.CaiAnlys(
                        cai=zc,
                        cai_type=constants.SHANG_CAI,
                        turn=turn,
                        score_update=[own_su],
                    )
                
                if can_walk:
                    ca.action=state.ActOption(
                        actor=actor,
                        type=constants.WALK_HORSE,
                        steps=walk_sn
                    )
                else:
                    ca.action = state.ActOption(
                        actor=actor,
                        type=constants.PLACE_HORSE,
                        pieces_num=place_pn,
                        steps=walk_sn
                    )
                self.state.cai_anlys = ca
                return ca
            case constants.FA_CAI:
                own_sc = -2
                self.state.players[self.state.turn].scores += own_sc
                own_su = state.ScoreUpdate(
                    player=turn,
                    score_change=own_sc
                )
                place_pn = 2
                walk_sn = constants.CAI_MAP[zc].caishu
                actor = (turn + 1) % len(self.state.players)

                for piece in self.state.players[actor].pieces:
                    if piece.pos == -1:
                        can_walk = False

                ca = state.CaiAnlys(
                    cai=zc,
                    cai_type=constants.FA_CAI,
                    turn=turn,
                    score_update=[own_su],
                )

                if can_walk:
                    ca.action = state.ActOption(
                        actor=actor,
                        type=constants.WALK_HORSE,
                        steps=walk_sn
                    )
                else:
                    ca.action = state.ActOption(
                        actor=actor,
                        type=constants.PLACE_HORSE,
                        pieces_num=place_pn,
                        steps=walk_sn,
                    )
                self.state.cai_anlys = ca
                return ca
            case constants.SAN_CAI:
                # ta zhen ben cai and ta bang ben cai
                for player in self.state.players:
                    ta_zbc = player.zhenbencai
                    if ta_zbc != None:
                        ta_caishu = constants.CAI_MAP[ta_zbc].caishu
                        bc_group = constants.CAISHU_MAP[ta_caishu]
                        if zc == ta_zbc:
                            actor = player.id
                            self.state.players[turn].scores += -3
                            self.state.players[actor].scores += 3
                            own_su = state.ScoreUpdate(
                                player=turn,
                                score_change=-3
                            )
                            ta_su = state.ScoreUpdate(
                                player=actor,
                                score_change=3
                            )
                            for piece in self.state.players[actor].pieces:
                                if piece.pos == -1:
                                    can_walk = False
                            ca = state.CaiAnlys(
                                cai=zc,
                                cai_type=constants.TA_ZHEN_BENCAI,
                                turn=turn,
                                score_update=[own_su, ta_su],
                            )
                            if can_walk:
                                ca.action = state.ActOption(
                                    actor=actor,
                                    type=constants.WALK_HORSE,
                                    steps=ta_caishu
                                )
                            else:
                                ca.action = state.ActOption(
                                    actor=actor,
                                    type=constants.PLACE_HORSE,
                                    pieces_num=3,
                                    steps=ta_caishu,
                                )
                            self.state.cai_anlys = ca
                            return ca
                        elif zc in bc_group:
                            actor = player.id
                            self.state.players[turn].scores += -2
                            self.state.players[actor].scores += 2
                            own_su = state.ScoreUpdate(
                                player=turn,
                                score_change=-2
                            )
                            ta_su = state.ScoreUpdate(
                                player=actor,
                                score_change=2
                            )
                            for piece in self.state.players[actor].pieces:
                                if piece.pos == -1:
                                    can_walk = False
                            ca = state.CaiAnlys(
                                cai=zc,
                                cai_type=constants.TA_BANG_BENCAI,
                                turn=turn,
                                score_update=[own_su, ta_su],
                            )
                            if can_walk:
                                ca.action = state.ActOption(
                                    actor=actor,
                                    type=constants.WALK_HORSE,
                                    steps=ta_caishu
                                )
                            else:
                                ca.action = state.ActOption(
                                    actor=actor,
                                    type=constants.PLACE_HORSE,
                                    pieces_num=3,
                                    steps=ta_caishu,
                                )
                            self.state.cai_anlys = ca
                            return ca
                
                # zhen zhuang and bang zhuang
                last_player_id = (turn - 1 + total_players) % total_players
                last_p_zc = self.state.players[last_player_id].ltst_zhicai
                if last_p_zc != None:
                    last_p_zc_caishu = constants.CAI_MAP[last_p_zc].caishu
                    last_p_zc_group = constants.CAISHU_MAP[last_p_zc_caishu]
                    zhuang_times = 1
                    turn_ele = self.state.turn_stack[-1]
                    if turn_ele.zhuang_times != None:
                        zhuang_times = turn_ele.zhuang_times + 1
                    # zhen zhuang
                    if zc == last_p_zc:
                        actor = turn
                        own_sc = -6
                        if zhuang_times < 3:
                            actor = last_player_id
                            own_sc /= 2
                            self.state.turn_stack.append(state.TurnEle(
                                reason=constants.ZHEN_ZHUANG,
                                player=turn,
                                zhuang_times=zhuang_times,
                            ))
                        self.state.players[turn].scores += own_sc
                        own_su = state.ScoreUpdate(
                            player=turn,
                            score_change=own_sc
                        )
                        for piece in self.state.players[actor].pieces:
                            if piece.pos == -1:
                                can_walk = False
                        ca = state.CaiAnlys(
                            cai=zc,
                            cai_type=constants.ZHEN_ZHUANG,
                            turn=turn,
                            score_update=[own_su],
                        )
                        if can_walk:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.WALK_HORSE,
                                steps=last_p_zc_caishu
                            )
                        else:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.PLACE_HORSE,
                                pieces_num=3,
                                steps=last_p_zc_caishu
                            )
                        self.state.cai_anlys = ca
                        return ca
                    # bang zhuang
                    elif zc in last_p_zc_group:
                        actor = turn
                        own_sc = -4
                        if zhuang_times < 3:
                            actor = last_player_id
                            own_sc /= 2
                            self.state.turn_stack.append(state.TurnEle(
                                reason=constants.BANG_ZHUANG,
                                player=turn,
                                zhuang_times=zhuang_times,
                            ))
                        self.state.players[turn].scores += own_sc
                        own_su = state.ScoreUpdate(
                            player=turn,
                            score_change=own_sc
                        )
                        for piece in self.state.players[actor].pieces:
                            if piece.pos == -1:
                                can_walk = False
                        ca = state.CaiAnlys(
                            cai=zc,
                            cai_type=constants.BANG_ZHUANG,
                            turn=turn,
                            score_update=[own_su],
                        )
                        if can_walk:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.WALK_HORSE,
                                steps=last_p_zc_caishu,
                            )
                        else:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.PLACE_HORSE,
                                pieces_num=3,
                                steps=last_p_zc_caishu
                            )
                        self.state.cai_anlys = ca
                        return ca

                # zhen ben cai
                if zbc != None:
                    zbc_caishu = constants.CAI_MAP[zbc].caishu
                    zbc_group = constants.CAISHU_MAP[zbc_caishu]
                    if zc == zbc:
                        actor = turn
                        self.state.players[turn].scores += 3
                        own_su = state.ScoreUpdate(
                            player=turn,
                            score_change=3
                        )
                        for piece in self.state.players[actor].pieces:
                            if piece.pos == -1:
                                can_walk = False
                        ca = state.CaiAnlys(
                            cai=zc,
                            cai_type=constants.ZHEN_BENCAI,
                            turn=turn,
                            score_update=[own_su],
                        )
                        if can_walk:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.WALK_HORSE,
                                steps=zbc_caishu
                            )
                        else:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.WALK_HORSE,
                                pieces_num=3,
                                steps=zbc_caishu
                            )
                        self.state.cai_anlys = ca
                        self.state.turn_stack.append(state.TurnEle(
                            reason=constants.ZHEN_BENCAI,
                            player=turn,
                        ))
                        return ca
                    elif zc in zbc_group:
                        actor = turn
                        self.state.players[turn].scores += 2
                        own_su = state.ScoreUpdate(
                            player=turn,
                            score_change=2
                        )
                        for piece in self.state.players[actor].pieces:
                            if piece.pos == -1:
                                can_walk = False
                        ca = state.CaiAnlys(
                            cai=zc,
                            cai_type=constants.BANG_BENCAI,
                            turn=turn,
                            score_update=[own_su],
                        )
                        if can_walk:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.WALK_HORSE,
                                steps=zbc_caishu,
                            )
                        else:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.PLACE_HORSE,
                                pieces_num=3,
                                steps=zbc_caishu,
                            )
                        self.state.cai_anlys = ca
                        self.state.turn_stack.append(state.TurnEle(
                            reason=constants.BANG_BENCAI,
                            player=turn,
                        ))
                        return ca
                    else:
                        actor = turn
                        zc_caishu = constants.CAI_MAP[zc].caishu
                        for piece in self.state.players[actor].pieces:
                            if piece.pos == -1:
                                can_walk = False
                        ca = state.CaiAnlys(
                            cai=zc,
                            cai_type=constants.SAN_CAI,
                            turn=turn,
                        )
                        if can_walk:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.WALK_HORSE,
                                steps=zc_caishu,
                            )
                        else:
                            ca.action = state.ActOption(
                                actor=actor,
                                type=constants.PLACE_HORSE,
                                pieces_num=1,
                                steps=zc_caishu,
                            )
                        self.state.cai_anlys = ca
                        return ca
                else:
                    self.state.players[turn].zhenbencai = zc
                    actor = turn
                    zc_caishu = constants.CAI_MAP[zc].caishu
                    for piece in self.state.players[actor].pieces:
                        if piece.pos == -1:
                            can_walk = False
                    ca = state.CaiAnlys(
                        cai=zc,
                        cai_type=constants.SHOU_ZHEN_BENCAI,
                        turn=turn,
                    )
                    if can_walk:
                        ca.action = state.ActOption(
                            actor=actor,
                            type=constants.WALK_HORSE,
                            steps=zc_caishu,
                        )
                    else:
                        ca.action = state.ActOption(
                            actor=actor,
                            type=constants.PLACE_HORSE,
                            pieces_num=1,
                            steps=zc_caishu,
                        )
                    self.state.cai_anlys = ca
                    return ca
        self.state.cai_anlys = None
        return None

    def execute_place(self) -> state.ActionResult:
        act_option = self.state.cai_anlys.action
        actor = act_option.actor
        if act_option.type != constants.PLACE_HORSE:
            return
        place_piece_ids = []
        added_piece_num = 0
        for piece in self.state.players[actor].pieces:
            if piece.pos == -1 and added_piece_num < act_option.pieces_num:
                place_piece_ids.append(piece.id)
        drt = 1
        mp_pos = -1 # moving piece start position
        board = self.state.board
        moved_pieces_list = []
        next_turn = self.state.next_turn
        for _ in range(act_option.steps):
            if drt > 0:
                


    def update_turn(self):
                        


                        
                        


                




                

                        
                            

                            
                            


