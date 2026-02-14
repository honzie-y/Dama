import { Link } from "react-router";

export default function BackButton({onClick, name} : {onClick: () => void, name: string}) {
    return <div  className="back-button" onClick={onClick}>
        <img src="/icons/horse.png" alt="horse-icon" className="horse-icon"/>
        <p>{name}</p>
    </div>
}