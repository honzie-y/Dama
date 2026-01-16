import { useGSAP } from "@gsap/react";
import gsap from "gsap";
import { ScrollTrigger } from "gsap/ScrollTrigger";
import { useEffect, useMemo, useRef, useState } from "react";
import BackButton from "../../components/BackButton";
import { useNavigate } from "react-router";
import { notgamecoins, havejiangcoins, nojiangcoins, type DisplayedCoins } from "./horsecoin-image.ts";

gsap.registerPlugin(ScrollTrigger);

export default function HorseCoin() {

    const navigate = useNavigate();
    const [displayedCoins, setDisplayedCoins] = useState<DisplayedCoins[]>([]);
    const [windowSize, setWindowSize] = useState<{width: number, height: number}>({width: window.innerWidth, height: window.innerHeight});
    const mainRef = useRef<HTMLElement>(null);
    const sectiononeRef = useRef<HTMLElement>(null);
    const titleRef = useRef<HTMLHeadingElement>(null);
    const subtitleoneRef = useRef<HTMLHeadingElement>(null);
    const centerimgRef = useRef<SVGImageElement>(null);
    const archaeDisRef = useRef<SVGAElement>(null);
    const publicColRef = useRef<SVGAElement>(null);
    const privateColRef = useRef<SVGAElement>(null);
    const sectiontwoRef = useRef<HTMLElement>(null);
    const subtitletwoRef = useRef<HTMLHeadingElement>(null);
    const coinmainRef = useRef<HTMLDivElement>(null);


    useEffect(() => {
        const handleResize = () => {
            setWindowSize({width: window.innerWidth, height: window.innerHeight});
        }

        window.addEventListener("resize", handleResize);
        return () => window.removeEventListener("resize", handleResize);
    },[]);


    useGSAP(() => {

        let tl = gsap.timeline({
            scrollTrigger: {
                trigger: sectiononeRef.current,
                start: "top top",
                end: "30% top",
                scrub: 1,
                toggleActions: "",
            },
        });

        tl.from(titleRef.current, {
            y: windowSize.height / 2,
            yPercent: -50,
            scale: 1.2,
        });

        tl.from(subtitleoneRef.current, {
            yPercent: 50,
            opacity: 0,
        });
        
        tl.from(centerimgRef.current, {
            opacity: 0,
        });
        

        tl.from(archaeDisRef.current, 
            {clipPath: "inset(0 100% 0 0)"} , 
        );

        tl.from(publicColRef.current, {
            clipPath: "inset(0 0 0 100%)"
        });

        tl.from(privateColRef.current, {
            clipPath: "inset(0 100% 0 0)"
        });

        
        tl.from(subtitletwoRef.current, {
            yPercent: 50,
            opacity: 0
        });


        tl.from(coinmainRef.current, {
            yPercent: 50,
            opacity: 0
        });



    }, [mainRef]);

    const clickGameCoins = () => {
        document.getElementById("sub-categories")?.classList.toggle("svg-reveal");
    }


    return <main ref={mainRef} className="horsecoin-main">
        <BackButton onClick={() => {navigate("/")}}/>
        <section ref={sectiononeRef}  className="horsecoin-section-one">
            <h1 ref={titleRef} className="horsecoin-title">打马钱币简述</h1>
            <div className="horsecoin-partone">
                <h2 ref={subtitleoneRef} className="horsecoin-subtitle">第一部分 出土与收藏情况</h2>
                <div className="horsecoin-partone-main">
                    {/* <div className="horsecoin-partone-unit">
                        <h3>出土情况 —— 数量较少</h3>
                        <p>陕西旬阳南宋铜器窖藏 —— 两枚打马格钱，正面有“龙驹之马”四字，背面是“吴□渥洼”。</p>
                        <p>俄罗斯滨海边疆地区的塞加城址 —— 金代的打马格钱，背面刻有“追风之马”。</p>
                        <p>江苏赣榆县的宋代窖藏等等。</p>
                    </div>
                    <div className="horsecoin-partone-unit">
                        <h3>博物馆馆藏与名家收藏 —— 收藏丰富</h3>
                        <p>《中国历代货币大系12》—— 收录405枚打马格钱，约260枚打马格钱由上海博物馆收藏，另外一百多枚钱币则由许多知名私人钱币收藏家提供，比如存云亭、叶迎君、戴葆庭、余榴梁等人。</p>
                        <p>《中国钱币大辞典·压胜钱编》—— 收录216枚的打马格钱，多来自私人收藏，仅一枚来自上海博物馆。</p>
                        <p>《中国花钱》—— 收录320枚打马格钱，对钱币的出处、尺寸等信息未作介绍。</p>
                    </div>
                    <div className="horsecoin-partone-unit">
                        <h3>民间收藏</h3>
                        <p>难以精确统计。古钱币论坛与拍卖平台偶有出现。</p>
                    </div> */}

                    <svg viewBox="0 0 1000 600" xmlns="http://www.w3.org/2000/svg" width={1000} height={600} className="horsecoin-partone-svg">
                        <image ref={centerimgRef} x={332} y={137} href="/images/horsecoin-center.jpg" className="horsecoin-center-img"/>
                        <g ref={archaeDisRef} id="archaeological-discovery">
                            <path d="M 640 200 L 637 197 L 670 13 L 740 13 L 740 16 L 672.5 16" fill="rgb(197, 177, 177)"/>
                            <text x={750} y={20} className="horsecoin-partone-title">出土情况 —— 数量较少</text>
                            <text x={750} y={50} className="horsecoin-partone-text">陕西旬阳南宋铜器窖藏 —— 两枚打</text>
                            <text x={750} y={70} className="horsecoin-partone-text">马格钱，正面有“龙驹之马”四字，</text>
                            <text x={750} y={90} className="horsecoin-partone-text">背面是“吴□渥洼”。</text>
                            <text x={750} y={110} className="horsecoin-partone-text">俄罗斯滨海边疆地区的塞加城址 ——</text>
                            <text x={750} y={130} className="horsecoin-partone-text">金代的打马格钱，背面刻有“追风</text>
                            <text x={750} y={150} className="horsecoin-partone-text">之马”。</text>
                            <text x={750} y={170} className="horsecoin-partone-text">江苏赣榆县的宋代窖藏等等。</text>
                        </g>
                        <g ref={privateColRef} id="private-collection">
                            <path d="M 600 450 L 740 450 L 740 453 L 600 453 Z" fill="rgb(197, 177, 177)"/>
                            <text x={750} y={455} className="horsecoin-partone-title">民间收藏</text>
                            <text x={750} y={485} className="horsecoin-partone-text">难以精确统计。古钱币论坛与拍卖</text>
                            <text x={750} y={505} className="horsecoin-partone-text">平台偶有出现。</text>
                        </g>
                        <g ref={publicColRef} id="public-collection">
                            <path d="M 320 300 L 240 300 L 240 303 L 320 303 Z" fill="rgb(197, 177, 177)"/>
                            <text x={0} y={100} className="horsecoin-partone-title">博物馆馆藏与名家收藏</text>
                            <text x={0} y={130} className="horsecoin-partone-title">—— 收藏丰富</text>
                            <text x={0} y={160} className="horsecoin-partone-text">中国历代货币大系12》—— 收录405</text>
                            <text x={0} y={180} className="horsecoin-partone-text">枚打马格钱，约260枚打马格钱由</text>
                            <text x={0} y={200} className="horsecoin-partone-text">上海博物馆收藏，另外一百多枚钱</text>
                            <text x={0} y={220} className="horsecoin-partone-text">币则由许多知名私人钱币收藏家提</text>
                            <text x={0} y={240} className="horsecoin-partone-text">供，比如存云亭、叶迎君、戴葆庭、</text>
                            <text x={0} y={260} className="horsecoin-partone-text">余榴梁等人。</text>
                            <text x={0} y={280} className="horsecoin-partone-text">《中国钱币大辞典·压胜钱编》—— </text>
                            <text x={0} y={300} className="horsecoin-partone-text">收录216枚的打马格钱，多来自私</text>
                            <text x={0} y={320} className="horsecoin-partone-text">人收藏，仅一枚来自上海博物馆。</text>
                            <text x={0} y={340} className="horsecoin-partone-text">《中国花钱》—— 收录320枚打马</text>
                            <text x={0} y={360} className="horsecoin-partone-text">格钱，对钱币的出处、尺寸等信息</text>
                            <text x={0} y={380} className="horsecoin-partone-text">未作介绍。</text>
                        </g>
                    </svg>
                </div>
            </div>
        </section>
        <section ref={sectiontwoRef} className="horsecoin-section-two">
            <div className="horsecoin-parttwo">
                <h2 ref={subtitletwoRef} className="horsecoin-subtitle">第二部分 分类与用途</h2>
                <div ref={coinmainRef} className="horsecoin-parttwo-main">
                    <div className="horsecoin-parttwo-categories">
                        <div className="horsecoin-svg-line">
                            <svg viewBox="0 0 100 250" width={100} height={250} xmlns="http://www.w3.org/2000/svg">
                                <text x={10} y={0} className="horsecoin-parttwo-category" onClick={() => setDisplayedCoins(notgamecoins)}>非游戏用钱</text>
                                <text x={80} y={0} className="horsecoin-parttwo-category" onClick={clickGameCoins}>游戏用钱</text>
                                <g id="sub-categories" className="svg-hidden">
                                    <path d="M 78 90 L 82 90 L 82 150 L 78 150 L 78 122 L 12 122 L 12 150 L 8 150 L 8 118 L 78 118 Z"/>
                                    <text x={80} y={160} className="horsecoin-parttwo-category" onClick={() => setDisplayedCoins(havejiangcoins)}>有将马钱</text>
                                    <text x={10} y={160} className="horsecoin-parttwo-category" onClick={() => setDisplayedCoins(nojiangcoins)}>无将马钱</text>
                                </g>
                                
                            </svg> 
                        </div>
                    </div>
                    <div className="horsecoin-parttwo-display">
                        { displayedCoins.length > 0 ? displayedCoins.map((item, index) => {
                            return (
                                <div className="horsecoin-parttwo-display-ele" key={index}>
                                    <img className="horsecoin-parttwo-image" src={item.src} alt={`${item.id}`} />
                                    <p>{item.description}</p>
                                </div>
                            );
                        }) : <h1 className="horsecoin-parttwo-note">请点击分类查看钱币。</h1> }
                    </div>
                </div>
            </div>
        </section>
    </main>
}

