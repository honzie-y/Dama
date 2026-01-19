import GameRules from "./GameRules";
import GameProcess from "./GameProcess";

export default function GameScene({}) {

  return (<group>
    <GameProcess />
    <GameRules />
  </group>)
}