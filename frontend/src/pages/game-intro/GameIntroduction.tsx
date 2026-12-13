import { useNavigate } from "react-router"
import BackButton from "../../components/BackButton";
import { useGSAP } from "@gsap/react";
import { SplitText } from "gsap/all";
import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";
import './game-intro.css';

gsap.registerPlugin(ScrollTrigger);

export default function GameIntroduction() {

    const navigate = useNavigate();


    useGSAP(() => {
        const titleSplit = new SplitText(".gameintro-title", {type: "chars"});
        
        let tl = gsap.timeline({
            defaults: {
                opacity: 0
            }
        });

        tl.from(titleSplit.chars, { yPercent: 100, stagger: 0.06 })
          .from(".arrow-icon1", { xPercent: 50, yPercent: -50 })
          .from(".gameintro-song", { yPercent: -50})
          .from(".arrow-icon2", { xPercent: -50, yPercent: -50 })
          .from(".gameintro-ming", { yPercent: -50})
          .from(".arrow-icon3", { yPercent: -50, xPercent: 50 })
          .from(".gameintro-qing", { yPercent: -50 });

        

    });

    return <main className="gameintro-main">
        <BackButton onClick={() => navigate("/")} name="返回"/>
        <h1 className="gameintro-title">打马游戏简史</h1>
        <img src="/icons/1.svg" alt="arrow" className="arrow-icon1"/>
        <section className="gameintro-section">
            <div className="gameintro-unit gameintro-song">
                <h2 className="gameintro-subtitle">宋代</h2>
                <div className="gameintro-unit-content">
                    <p>
                        <b>起源</b> —— 出现于宋代，由樗蒲演变，游戏方式是掷采行棋，移动代表马的棋子，以到终点为胜，常作为赌博用。
                    </p>
                    <p>
                        <b>类型</b> —— 当时至少有四种玩法，有关西马、依经马、宣和马、另一种有五十马棋子的名字则失传。
                    </p>
                    <p>
                        <b>文人轶事</b> —— 宋朝女词人李清照喜欢依经马。绍兴四年(1134年)时，她因靖康之变后颠波流离，为抒发郁闷与回忆快乐的过往，就纪录依经马规则，又增添赞美的词句，以让游戏更具风雅，写成《打马图经》一书。除《打马图经》规则外，宋朝其余三种如今已失传。
                    </p>
                </div>
            </div>
            <img src="/icons/1.svg" alt="arrow" className="arrow-icon2"/>
            <div className="gameintro-unit gameintro-ming">
                <h2 className="gameintro-subtitle">明代</h2>
                <div className="gameintro-unit-content">
                    <p>
                        <b>变化</b> —— 依旧流传打马，但与宋朝时玩法并不同。苏州地区也有人玩《打马图经》的打马。
                    </p>
                    <p>
                        <b>后世评价与发展</b> —— 谢肇淛认为李清照纪录、修饰的依经马，较其他局戏风雅，乐意教其他人玩，但批评赌博有些花钱。错把李清照的依经马当成宣和马的文翔凤，认为棋子常放刚上棋盘又立即打下，难以游戏，自己又创造朝京马，收录于陶珽的《说郛续》。
                    </p>
                </div>
            </div>
            <img src="/icons/1.svg" alt="arrow" className="arrow-icon3"/>
            <div className="gameintro-unit gameintro-qing">
                <h2 className="gameintro-subtitle">清代</h2>
                <div className="gameintro-unit-content">
                    <p>
                        <b>衰落</b> —— 清朝初期，周亮工的友人在福建重印《打马图经》。当时安徽一带，依然有人玩，但北方已无人知晓。
                    </p>
                </div>
            </div>
        </section>
    </main>
}