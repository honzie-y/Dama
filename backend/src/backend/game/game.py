from uuid import uuid4
from . import state
from . import constants
import random
from .command import GameCommand

class Game:
    def __init__(self, amount: int):
        self.game_id = uuid4()
        self.state = state.GameState(amount=amount)

    def process_command(self, command: GameCommand) -> state.GameUpdate:
        if command.type != self.state.requested_command:
            return state.GameUpdate(
                error=state.ErrorMessage(
                    code="INVALID_COMMAND",
                    message=f"expected command is {self.state.requested_command}"
                )
            )
        match command.type:
            case "roll":
                self.zhicai()
                ca = self.analyze_cai()
                if ca.action.type == constants.PLACE_HORSE:
                    ar = self.execute_place()
                    self.state.requested_command = "update_turn"
                    return state.GameUpdate(
                        turn=self.state.turn,
                        normal_turn=self.state.normal_turn,
                        turn_stack=self.state.turn_stack,
                        cai_anlys=ca,
                        action_result=ar,
                        expected_command="update_turn",
                    )
                else:
                    self.state.requested_command = "move"
                    return state.GameUpdate(
                        turn=self.state.turn,
                        normal_turn=self.state.normal_turn,
                        turn_stack=self.state.turn_stack,
                        cai_anlys=ca,
                        expected_command="move",
                    )
            case "move":
                ar = self.execute_walk()
                self.state.requested_command = "update_turn"
                return state.GameUpdate(
                    turn=self.state.turn,
                    normal_turn=self.state.normal_turn,
                    turn_stack=self.state.turn_stack,
                    action_result=ar,
                    expected_command="update_turn",
                )
            case "update_turn":
                self.update_turn()
                self.state.requested_command = "roll"
                return state.GameUpdate(
                    turn=self.state.turn,
                    normal_turn=self.state.normal_turn,
                    turn_stack=self.state.turn_stack,
                    expected_command="roll",
                )
            case _:
                raise ValueError("unknown command")

    def zhicai(self):
        cai = tuple(sorted(random.randint(1, 6) for _ in range(3)))
        self.state.players[self.state.turn].ltst_zhicai = cai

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
                
                if zbc is not None and constants.CAI_MAP[zc].caishu == constants.CAI_MAP[zbc].caishu:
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
                    if ta_zbc is not None:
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
                if last_p_zc is not None:
                    last_p_zc_caishu = constants.CAI_MAP[last_p_zc].caishu
                    last_p_zc_group = constants.CAISHU_MAP[last_p_zc_caishu]
                    zhuang_times = 1
                    turn_ele = self.state.turn_stack[-1]
                    if turn_ele.zhuang_times is not None:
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
                if zbc is not None:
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
            case _:
                raise ValueError("unknown cai type")
            
                

    def execute_place(self) -> state.ActionResult:
        act_option = self.state.cai_anlys.action
        if act_option.type != constants.PLACE_HORSE:
            return None
        actor = act_option.actor
        place_pieces: list[state.HorsePiece] = []
        added_piece_num = 0
        for piece in self.state.players[actor].pieces:
            if piece.pos == -1 and added_piece_num < act_option.pieces_num:
                place_pieces.append(piece)
        drt = 1
        mp_pos = -1 # moving piece start position
        board = self.state.board
        moved_pieces_list: list[state.MovedPieces] = []
        score_update_list: list[state.ScoreUpdate] = []
        for _ in range(act_option.steps):
            match drt:
                case 1:
                    if (len(board[mp_pos + drt].horses) == 0) or (mp_pos + drt == 0):
                        mp_pos += drt
                        continue
                    if board[mp_pos + drt].horses[0].owner == actor:
                        mp_pos += drt
                    else:
                        if (len(board[mp_pos + drt].horses) > len(place_pieces)) or (mp_pos + drt == 9):
                            drt *= -1
                            if mp_pos == 0:
                                break
                            mp_pos += drt
                        else:
                            mp_pos += drt
                case -1:
                    if mp_pos + drt <= 0:
                        mp_pos += drt
                        drt *= -1
                    else:
                        mp_pos += drt
        if mp_pos == 9:
            self.state.players[actor].scores += 1
            score_update_list.append(state.ScoreUpdate(
                player=actor,
                score_change=1
            ))
        if len(board[mp_pos].horses) > 0:
            if board[mp_pos].horses[0].owner == actor:
                occupy_hps: list[state.HorsePiece] = []
                for piece in place_pieces:
                    new_piece = state.HorsePiece(
                        id=piece.id,
                        owner=piece.owner,
                        texture=piece.texture,
                        pos=mp_pos,
                    )
                    self.state.board[mp_pos].horses.append(new_piece)
                    self.state.players[actor].pieces[piece.id].pos = mp_pos
                    occupy_hps.append(new_piece)
                self.state.turn_stack.append(state.TurnEle(
                    reason=constants.OVERLAP_PIECES,
                    player=actor,
                ))
                moved_pieces_list.append(state.MovedPieces(
                    player=actor,
                    pieces=occupy_hps,
                ))
            else:
                attacked_hps: list[state.HorsePiece] = []
                attacked_p = board[mp_pos].horses[0].owner
                for piece in board[mp_pos].horses:
                    self.state.players[piece.owner].pieces[piece.id].pos = -1
                    attacked_hps.append(state.HorsePiece(
                        id=piece.id,
                        owner=piece.owner,
                        texture=piece.texture,
                        pos=-1,
                    ))
                attacking_hps: list[state.HorsePiece] = []
                self.state.board[mp_pos].horses = []
                for piece in place_pieces:
                    new_piece = state.HorsePiece(
                        id=piece.id,
                        owner=piece.owner,
                        texture=piece.texture,
                        pos=mp_pos,
                    )
                    self.state.board[mp_pos].horses.append(new_piece)
                    self.state.players[actor].pieces[piece.id].pos = mp_pos
                    attacking_hps.append(new_piece)
                self.state.players[actor].scores += len(attacked_hps)
                self.state.turn_stack.append(state.TurnEle(
                    reason=constants.ATTACK_PIECES,
                    player=actor,
                ))
                score_update_list.append(state.ScoreUpdate(
                    player=actor,
                    score_change=len(attacked_hps),
                ))
                moved_pieces_list.append(state.MovedPieces(
                    player=attacked_p,
                    pieces=attacked_hps,
                ))
                moved_pieces_list.append(state.MovedPieces(
                    player=actor,
                    pieces=attacking_hps,
                ))
        return state.ActionResult(
            score_update=score_update_list,
            moved_pieces=moved_pieces_list,
        )

    def execute_walk(self, ch: state.ChosenHorse) -> state.ActionResult:
        act_option = self.state.cai_anlys.action
        if act_option.type != constants.WALK_HORSE:
            raise ValueError("action type should be walk_horse")
        actor = self.state.cai_anlys.action.actor
        if actor != ch.actor:
            raise ValueError("player who chose horses to walk does not match the player in cai analysis")
        walk_pieces = ch.pieces
        drt = 1
        starting_pos = walk_pieces[0].pos
        mp_pos = walk_pieces[0].pos
        board = self.state.board
        cai_type = self.state.cai_anlys.cai_type
        moved_pieces_list: list[state.MovedPieces] = []
        score_update_list: list[state.ScoreUpdate] = []
        steps = act_option.steps

        if 84 <= starting_pos <= 88:
            if self.state.cai_anlys.cai in constants.JIA_CAI_MAP.keys:
                steps = constants.JIA_CAI_MAP[self.state.cai_anlys.cai]
            else:
                return None

        reach_n = -1
        if starting_pos == 89:
            match cai_type:
                case constants.HH_GUI_CAI:
                    reach_n = constants.CAI_MAP[self.state.cai_anlys.cai_type].n
                case constants.ZHEN_BENCAI, constants.TA_ZHEN_BENCAI, constants.ZHEN_ZHUANG, constants.BANG_ZHUANG:
                    reach_n = 3
                case constants.FA_CAI:
                    reach_n = 2
            if reach_n == -1:
                return None
        
        for _ in range(steps):
            match drt:
                case 1:
                    match mp_pos + drt:
                        # long xi jian, yu men guan, qian yang jian, sha yuan jian,
                        case 9, 18, 27, 36:
                            if len(board[mp_pos + drt].horses) > 0 and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                if len(board[mp_pos + drt].horses) > len(walk_pieces) and board[mp_pos + drt].horses[0].owner != actor:
                                    break
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        # han gu guan
                        case 45:
                            if self.state.hgg_conquered:
                                if len(board[mp_pos + drt].horses) > 0 and board[mp_pos + drt].horses[0].owner != actor:
                                    drt *= -1
                                    if len(board[mp_pos + drt].horses) > len(walk_pieces) and board[mp_pos + drt].horses[0].owner != actor:
                                        break
                                    mp_pos += drt
                                else:
                                    mp_pos += drt
                            else:
                                if len(walk_pieces) >= 10:
                                    mp_pos += drt
                                    self.state.hgg_conquered = True
                                    self.state.players[actor].scores += 20 # reward for the first player that passes han gu guan
                                    score_update_list.append(state.ScoreUpdate(
                                        player=actor,
                                        score_change=20,
                                    ))
                                else:
                                    drt *= -1
                                    if len(board[mp_pos + drt].horses) > len(walk_pieces) and board[mp_pos + drt].horses[0].owner != actor:
                                        break
                                    mp_pos += drt
                        case x if 1 <= x <= 44:
                            if len(board[mp_pos + drt].horses) > len(walk_pieces) and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                if len(board[mp_pos + drt].horses) > len(walk_pieces) and board[mp_pos + drt].horses[0].owner != actor:
                                    break
                                if mp_pos + drt == -1:
                                    break
                                mp_pos += drt
                            else:
                                mp_pos += drt 
                        # tai pu si, tian si jian, qi ze yuan
                        case 54, 63, 72:
                            if len(board[mp_pos + drt].horses) > 0 and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                if len(board[mp_pos + drt].horses) > 1 and board[mp_pos + drt].horses[0].owner != actor:
                                    break
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        # the latter half
                        case x if 45 < x < 81:
                            if len(board[mp_pos + drt].horses) > 1 and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                match mp_pos + drt:
                                    case 45, 54, 63, 72:
                                        if len(board[mp_pos + drt].horses) > 0 and board[mp_pos + drt].horses[0].owner != actor:
                                            break
                                    case _:
                                        if len(board[mp_pos + drt].horses) > 1 and board[mp_pos + drt].horses[0].owner != actor:
                                            break
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        # fei long yuan
                        case 81:
                            match cai_type:
                                case constants.ZHEN_BENCAI, constants.TA_ZHEN_BENCAI, constants.HH_GUI_CAI:
                                    if len(walk_pieces) < 20:
                                        drt *= -1
                                        if len(board[mp_pos + drt].horses) > 1 and board[mp_pos + drt].horses[0].owner != actor:
                                            break
                                        mp_pos += drt
                                    else:
                                        mp_pos += drt
                                case _:
                                    drt *= -1
                                    if len(board[mp_pos + drt].horses) > 1 and board[mp_pos + drt].horses[0].owner != actor:
                                        break
                                    mp_pos += drt
                        case x if 82 <= x <= 88:
                            if len(board[mp_pos + drt].horses) > 0:
                                drt *= -1
                                if len(board[mp_pos + drt].horses) > 0:
                                    break
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        case 89:    
                            mp_pos += drt
                        case 90:
                            mp_pos += drt
                            break
                case -1:
                    match mp_pos + drt:
                        case -1:
                            drt *= -1
                            mp_pos += drt
                        case 0, 81:
                            mp_pos += drt
                        # long xi jian, yu men guan, qian yang jian, sha yuan jian, han gu guan
                        case 9, 18, 27, 36, 45, 54, 63, 72:
                            if len(board[mp_pos + drt].horses) > 0 and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        case x if 1 <= x <= 44:
                            if len(board[mp_pos + drt].horses) > len(walk_pieces) and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        case x if 45 < x < 81:
                            if len(board[mp_pos + drt].horses) > 1 and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                mp_pos += drt
                            else:
                                mp_pos += drt
                        case x if 82 <= x <= 86:
                            if len(board[mp_pos + drt].horses) > 0 and board[mp_pos + drt].horses[0].owner != actor:
                                drt *= -1
                                mp_pos += drt
                            else:
                                mp_pos += drt
        
        if mp_pos == 90:
            match starting_pos:
                case 84:                    
                    self.state.players[actor].scores += 40 # xi man reward for winner
                    score_update_list(state.ScoreUpdate(
                        player=actor,
                        score_change=40
                    ))
                    self.state.board[starting_pos].horses = [p for p in self.state.board[starting_pos].horses if p.owner != actor] # clear the pieces on the starting position
                    reach_des_hps: list[state.HorsePiece] = []
                    for piece in walk_pieces:
                        new_piece = state.HorsePiece(
                            id=piece.id,
                            owner=piece.owner,
                            texture=piece.texture,
                            pos=90,
                        )
                        self.state.players[actor].pieces[piece.id].pos = 90
                        reach_des_hps.append(new_piece)
                        self.state.board[mp_pos].horses.append(new_piece)
                    moved_pieces_list.append(state.MovedPieces(
                        player=actor,
                        pieces=reach_des_hps,
                    ))
                case 89:
                    reward_n = reach_n
                    reach_des_hps: list[state.HorsePiece] = []
                    reach_des_pids: list[int] = []
                    for piece in walk_pieces:
                        if reach_n > 0: 
                            new_piece = state.HorsePiece(
                                id=piece.id,
                                owner=piece.owner,
                                texture=piece.texture,
                                pos=90,
                            )
                            self.state.players[actor].pieces[piece.id].pos == 90
                            self.state.board[mp_pos].horses.append(new_piece)
                            reach_des_hps.append(new_piece)
                            reach_des_pids.append(piece.id)
                            reach_n -= 1
                        else:
                            break
                    self.state.board[89].horses = [p for p in self.state.board[89].horses if p.owner != actor and not p.id in reach_des_pids]
                    moved_pieces_list.append(state.MovedPieces(
                        player=actor,
                        pieces=reach_des_hps
                    ))
                    self.state.players[actor].scores += reward_n
                    score_update_list.append(state.ScoreUpdate(
                        player=actor,
                        score_change=reward_n,
                    ))
                case _:
                    self.state.players[actor].scores += 20 # cu man reward for winner
                    score_update_list(state.ScoreUpdate(
                        player=actor,
                        score_change=20,
                    ))
                    self.state.board[starting_pos].horses = [p for p in self.state.board[starting_pos].horses if p.owner != actor] # clear the pieces on the starting position
                    reach_des_hps: list[state.HorsePiece] = []
                    for piece in walk_pieces:
                        new_piece = state.HorsePiece(
                            id=piece.id,
                            owner=piece.owner,
                            texture=piece.texture,
                            pos=90,
                        )
                        self.state.players[actor].pieces[piece.id].pos = 90
                        self.state.board[mp_pos].horses.append(new_piece)
                        reach_des_hps.append(new_piece)
                    moved_pieces_list.append(state.MovedPieces(
                        player=actor,
                        pieces=reach_des_hps
                    ))

            has_won = True
            for piece in self.state.players[actor].pieces:
                if piece.pos != 90:
                    has_won = False
            if has_won:
                self.state.winner = actor
                return state.ActionResult(
                    score_update=score_update_list,
                    moved_pieces=moved_pieces_list,
                    winner=actor,
                )
            else:
                return state.ActionResult(
                    score_update=score_update_list,
                    moved_pieces=moved_pieces_list,
                )
            
        if mp_pos % 9 == 0 and mp_pos != 0 and mp_pos != 81:
            self.state.players[actor].scores += 1
            score_update_list.append(state.ScoreUpdate(
                player=actor,
                score_change=1,
            ))

        match mp_pos:
            case x if x % 9 == 0:
                occupy_hps: list[state.HorsePiece] = []
                for piece in walk_pieces:
                    new_piece = state.HorsePiece(
                        id=piece.id,
                        owner=piece.owner,
                        texture=piece.texture,
                        pos=mp_pos,
                    )
                    self.state.players[actor].pieces[piece.id].pos = mp_pos
                    self.state.board[mp_pos].horses.append(new_piece)
                    occupy_hps.append(new_piece)
                self.state.board[starting_pos].horses = [p for p in self.state.board[starting_pos].horses if p.owner != actor]
                moved_pieces_list.append(state.MovedPieces(
                    player=actor,
                    pieces=occupy_hps,
                ))
            case _:
                if len(board[mp_pos].horses) > 0:
                    if board[mp_pos].horses[0].owner == actor:
                        occupy_hps: list[state.HorsePiece] = []
                        for piece in walk_pieces:
                            new_piece = state.HorsePiece(
                                id=piece.id,
                                owner=piece.owner,
                                texture=piece.texture,
                                pos=mp_pos,
                            )
                            self.state.players[actor].pieces[piece.id].pos = mp_pos
                            self.state.board[mp_pos].horses.append(new_piece)
                            occupy_hps.append(new_piece)
                        self.state.board[starting_pos].horses = [p for p in self.state.board[starting_pos].horses if p.owner != actor]
                        self.state.turn_stack.append(state.TurnEle(
                            reason=constants.OVERLAP_PIECES,
                            player=actor,
                        ))
                        moved_pieces_list.append(state.MovedPieces(
                            player=actor,
                            pieces=occupy_hps,
                        ))
                    else:
                        attacked_hps: list[state.HorsePiece] = []
                        attacked_p = self.state.board[mp_pos].horses[0].owner
                        for piece in board[mp_pos].horses:
                            self.state.players[piece.owner].pieces[piece.id].pos = -1
                            attacked_hps.append(state.HorsePiece(
                                id=piece.id,
                                owner=piece.owner,
                                texture=piece.texture,
                                pos=-1,
                            ))
                        self.state.board[mp_pos].horses = []
                        attacking_hps: list[state.HorsePiece] = []
                        for piece in walk_pieces:
                            new_piece = state.HorsePiece(
                                id=piece.id,
                                owner=piece.owner,
                                texture=piece.texture,
                                pos=mp_pos,
                            )
                            self.state.board[mp_pos].horses.append(new_piece)
                            self.state.players[actor].pieces[piece.id].pos = mp_pos
                            attacking_hps.append(new_piece)
                        self.state.board[starting_pos].horses = [p for p in self.state.board[starting_pos].horses if p.owner != actor]
                        self.state.players[actor].scores += len(attacked_hps)
                        self.state.turn_stack.append(state.TurnEle(
                            reason=constants.ATTACK_PIECES,
                            player=actor,
                        ))
                        score_update_list.append(state.ScoreUpdate(
                            player=actor,
                            score_change=len(attacked_hps),
                        ))
                        moved_pieces_list.append(state.MovedPieces(
                            player=attacked_p,
                            pieces=attacked_hps,
                        ))
                        moved_pieces_list.append(state.MovedPieces(
                            player=actor,
                            pieces=attacking_hps,
                        ))
        return state.ActionResult(
            score_update=score_update_list,
            moved_pieces=moved_pieces_list,
        )                     

    def update_turn(self):
        if len(self.state.turn_stack) > 0:
            new_turn = self.state.turn_stack.pop()
            self.state.turn = new_turn.player
        else:
            self.state.turn = (self.state.normal_turn + 1) % len(self.state.players)
            self.state.normal_turn = self.state.turn
                        


                        
                        


                




                

                        
                            

                            
                            


