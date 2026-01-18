export default function BackButton({onClick} : {onClick: () => void}) {
    return <div className="back-button" onClick={onClick}>
        <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
        <p>返回</p>
    </div>
}